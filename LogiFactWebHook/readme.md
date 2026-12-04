openssl req -x509 -newkey rsa:2048 -keyout server.key -out server.crt -days 365 -nodes -subj "/CN=localhost"

go run main.go

4. Testowanie
Przyk≥adowe wywo≥anie:

curl -k -X POST https://localhost:8443/webhook
-H "Content-Type: application/json"
-d '{"event":"order.created","data":{"order_id":12345}}'

Odpowiedü:

{
"status": "ok",
"message": "Dane odebrane",
"time": "2026-12-03T..."
}