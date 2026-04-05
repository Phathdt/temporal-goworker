# Luồng thanh toán với Temporal

## Tổng quan

```
User checkout
     │
     ▼
ReserveInventory          ← giữ hàng ngay lập tức
     │
     ▼
workflow.Select ──────────────────────────┐
     │                                    │
  signal: PaymentReceived             timer: 30 phút
     │                                    │
     ▼                                    ▼
ChargePayment             ReleaseInventory + SendTimeoutEmail
     │                                    │
  success │ fail                          ▼
          │                           workflow end
     ▼    ▼
ConfirmInventory    ReleaseInventory
NotifyWarehouse
SendConfirmEmail
     │
     ▼
Await delivery signal     ← sleep nhiều ngày, durable
     │
     ▼
SendReviewRequest
     │
     ▼
workflow end
```

---

## Các thành phần

### Workflow: `CheckoutWorkflow`

```go
func CheckoutWorkflow(ctx workflow.Context, order Order) error {
    // 1. Giữ hàng
    if err := workflow.ExecuteActivity(ctx, ReserveInventory, order).Get(ctx, nil); err != nil {
        return err
    }

    // 2. Race: payment signal vs 30-phút timer
    var paymentInfo PaymentInfo
    timerFired := false

    sel := workflow.NewSelector(ctx)
    sel.AddReceive(PaymentReceivedSignal, func(ch workflow.ReceiveChannel, _ bool) {
        ch.Receive(ctx, &paymentInfo)
    })
    sel.AddFuture(workflow.NewTimer(ctx, 30*time.Minute), func(_ workflow.Future) {
        timerFired = true
    })
    sel.Select(ctx)

    // 3. Timeout path
    if timerFired {
        workflow.ExecuteActivity(ctx, ReleaseInventory, order).Get(ctx, nil)
        workflow.ExecuteActivity(ctx, SendTimeoutEmail, order).Get(ctx, nil)
        return nil
    }

    // 4. Charge thật
    if err := workflow.ExecuteActivity(ctx, ChargePayment, paymentInfo).Get(ctx, nil); err != nil {
        workflow.ExecuteActivity(ctx, ReleaseInventory, order).Get(ctx, nil)
        return err
    }

    // 5. Happy path
    workflow.ExecuteActivity(ctx, ConfirmInventory, order).Get(ctx, nil)
    workflow.ExecuteActivity(ctx, NotifyWarehouse, order).Get(ctx, nil)
    workflow.ExecuteActivity(ctx, SendConfirmEmail, order).Get(ctx, nil)

    // 6. Chờ giao hàng
    var delivery DeliveryInfo
    DeliverySignal.Receive(ctx, &delivery)

    workflow.ExecuteActivity(ctx, SendReviewRequest, order).Get(ctx, nil)
    return nil
}
```

### Webhook handler

```go
func (h *Handler) HandlePaymentWebhook(w http.ResponseWriter, r *http.Request) {
    body, err := io.ReadAll(r.Body)
    if err != nil {
        w.WriteHeader(http.StatusBadRequest)
        return
    }

    // 1. Verify chữ ký
    signature := r.Header.Get("X-Signature")
    if !verifyHMAC(body, signature, h.webhookSecret) {
        w.WriteHeader(http.StatusUnauthorized)
        return
    }

    // 2. Parse payload
    var payload PaymentWebhookPayload
    if err := json.Unmarshal(body, &payload); err != nil {
        w.WriteHeader(http.StatusBadRequest)
        return
    }

    // 3. Idempotency check
    key := "webhook:processed:" + payload.TransactionID
    ok, _ := h.redis.SetNX(r.Context(), key, 1, 24*time.Hour)
    if !ok {
        w.WriteHeader(http.StatusOK) // đã xử lý rồi
        return
    }

    // 4. Chỉ xử lý nếu SUCCESS
    if payload.Status != "SUCCESS" {
        w.WriteHeader(http.StatusOK)
        return
    }

    // 5. Signal Temporal
    err = h.temporalClient.SignalWorkflow(
        r.Context(),
        "checkout-"+payload.OrderID,
        "",
        "payment-received",
        PaymentInfo{
            Amount:        payload.Amount,
            TransactionID: payload.TransactionID,
            Method:        payload.Method,
        },
    )
    if err != nil {
        var notFound *serviceerror.NotFound
        if errors.As(err, &notFound) {
            // Workflow đã timeout — refund
            h.refundService.Refund(payload.TransactionID, payload.Amount)
            w.WriteHeader(http.StatusOK)
            return
        }
        w.WriteHeader(http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusOK)
}
```

---

## Edge cases

### 1. User thanh toán đúng lúc timer hết (race condition)

**Tình huống:** Timer 30 phút vừa fire, workflow đang chạy `ReleaseInventory`, đúng lúc đó webhook `PaymentReceived` đến.

**Vấn đề:** Temporal đã chọn timer trong `workflow.Select` — signal đến sau bị bỏ qua. Nhưng payment gateway đã charge tiền thật.

**Xử lý:**

- `SignalWorkflow` trả về lỗi `NotFound` (workflow đã closed)
- Webhook handler bắt lỗi này và gọi `refundService.Refund()`
- Log lại để audit

```go
if errors.As(err, &notFound) {
    h.refundService.Refund(payload.TransactionID, payload.Amount)
}
```

**Lưu ý:** Window nguy hiểm rất nhỏ (vài millisecond) nhưng phải handle, đặc biệt ở traffic cao.

---

### 2. Gateway retry webhook nhiều lần

**Tình huống:** Server trả 500 hoặc timeout, gateway retry → signal được gửi 2–3 lần → `ChargePayment` bị gọi nhiều lần.

**Xử lý:** Idempotency key trong Redis trước khi signal.

```go
key := "webhook:processed:" + payload.TransactionID
ok, _ := h.redis.SetNX(ctx, key, 1, 24*time.Hour)
if !ok {
    return // bỏ qua, đã xử lý
}
```

**Lưu ý thêm:** `ChargePayment` activity cũng nên tự idempotent — gửi `transactionID` làm idempotency key cho payment gateway.

---

### 3. `ReserveInventory` thành công nhưng worker crash ngay sau đó

**Tình huống:** Activity đã trừ stock, nhưng workflow chưa kịp persist event → Temporal replay lại từ đầu → `ReserveInventory` bị gọi lần 2.

**Xử lý:** Activity phải idempotent — check xem orderID đã được reserve chưa trước khi trừ stock.

```go
func ReserveInventory(ctx context.Context, order Order) error {
    // Check trước
    existing, _ := db.GetReservation(order.ID)
    if existing != nil {
        return nil // đã reserve rồi, bỏ qua
    }
    return db.CreateReservation(order.ID, order.Items)
}
```

---

### 4. `ChargePayment` thành công nhưng activity trả về lỗi mạng

**Tình huống:** Payment gateway đã charge tiền, nhưng response về bị timeout → Temporal retry activity → charge lần 2.

**Xử lý:** Gửi `idempotencyKey` (vd: `orderID`) lên payment gateway. Mọi gateway lớn (Stripe, MoMo, VNPay) đều support.

```go
func ChargePayment(ctx context.Context, info PaymentInfo) error {
    return gateway.Charge(ChargeRequest{
        IdempotencyKey: info.OrderID, // gateway deduplicate
        Amount:         info.Amount,
        Method:         info.Method,
    })
}
```

---

### 5. Hết hàng sau khi đã reserve (oversell)

**Tình huống:** `ReserveInventory` thành công lúc còn 1 sản phẩm, nhưng trước khi `ConfirmInventory` thì admin xóa stock khỏi hệ thống.

**Xử lý:** `ConfirmInventory` kiểm tra lại tồn kho thật. Nếu không còn → refund, cancel order, notify user.

```go
func ConfirmInventory(ctx context.Context, order Order) error {
    ok, err := db.ConfirmReservation(order.ID)
    if err != nil || !ok {
        return temporal.NewApplicationError("oversell", "INVENTORY_GONE")
    }
    return nil
}
```

Workflow catch lỗi này và chạy compensation:

```go
if err := workflow.ExecuteActivity(ctx, ConfirmInventory, order).Get(ctx, nil); err != nil {
    workflow.ExecuteActivity(ctx, RefundPayment, paymentInfo)
    workflow.ExecuteActivity(ctx, SendOversellEmail, order)
    return err
}
```

---

### 6. `NotifyWarehouse` fail liên tục (warehouse service down)

**Tình huống:** Tiền đã charge, nhưng warehouse API down → Temporal retry mãi → order bị kẹt.

**Xử lý:** Set `MaximumAttempts` và `ScheduleToCloseTimeout` hợp lý. Sau khi hết retry → alert ops, không để workflow chạy vô tận.

```go
warehouseCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
    StartToCloseTimeout:    30 * time.Second,
    ScheduleToCloseTimeout: 2 * time.Hour,   // tổng thời gian tối đa
    RetryPolicy: &temporal.RetryPolicy{
        MaximumAttempts:    10,
        InitialInterval:    5 * time.Second,
        BackoffCoefficient: 2.0,
        MaximumInterval:    5 * time.Minute,
    },
})
if err := workflow.ExecuteActivity(warehouseCtx, NotifyWarehouse, order).Get(ctx, nil); err != nil {
    // Alert ops qua PagerDuty/Slack, manual intervention
    workflow.ExecuteActivity(ctx, AlertOps, order, err)
}
```

---

### 7. User đóng tab trước khi thanh toán xong

**Tình huống:** Workflow đang `workflow.Select` chờ signal, user không làm gì → timer 30 phút hết → `ReleaseInventory` chạy bình thường.

**Không cần xử lý thêm** — đây là happy path của timeout branch. Timer tự cleanup.

---

### 8. Delivery signal không bao giờ đến

**Tình huống:** Shipping service bị lỗi, không gửi signal "delivered" → workflow block mãi tại `DeliverySignal.Receive()`.

**Xử lý:** Thêm timeout cho bước chờ delivery.

```go
deliveryCtx, cancel := workflow.WithCancel(ctx)
sel := workflow.NewSelector(ctx)

sel.AddReceive(DeliverySignal, func(ch workflow.ReceiveChannel, _ bool) {
    ch.Receive(deliveryCtx, &delivery)
    cancel()
})
sel.AddFuture(workflow.NewTimer(ctx, 30*24*time.Hour), func(_ workflow.Future) {
    // 30 ngày không có signal → alert ops
    workflow.ExecuteActivity(ctx, AlertOps, order, "delivery_timeout")
})
sel.Select(ctx)
```

---

## Tóm tắt edge cases

| Edge case                        | Giải pháp                                                |
| -------------------------------- | -------------------------------------------------------- |
| Thanh toán đúng lúc timer hết    | Bắt `NotFound` lỗi → auto refund                         |
| Gateway retry webhook            | Idempotency key trong Redis                              |
| Activity replay sau crash        | Activity tự idempotent (check trước khi thực hiện)       |
| Charge thành công nhưng lỗi mạng | Idempotency key gửi lên payment gateway                  |
| Hết hàng sau reserve             | `ConfirmInventory` check lại → refund nếu không còn      |
| Warehouse service down           | `MaximumAttempts` + `ScheduleToCloseTimeout` → alert ops |
| User đóng tab                    | Timer tự xử lý → `ReleaseInventory`                      |
| Delivery signal không đến        | Timer 30 ngày → alert ops                                |
