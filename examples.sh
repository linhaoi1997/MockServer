# add transmit for http
curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"HTTP","method":"GET","local_path":"/v5/*","remote_address":"https://api-testnet.bybit.com","mode":"Transmit"}'  \
  127.0.0.1:1323/proxy

# add transmit for ws
curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"WS","method":"GET","local_path":"/v5/private","remote_address":"wss://stream.bybit.com/v5/private","mode":"Transmit"}' \
   127.0.0.1:1323/proxy

