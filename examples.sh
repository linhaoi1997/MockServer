# add transmit for http

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"HTTP","method":"GET","local_path":"/v5/*","remote_address":"https://api-testnet.bybit.com","mode":"Transmit"}'  \
  127.0.0.1:1323/proxy

curl -v http://127.0.0.1:1323/v5/market/time

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"HTTP","method":"POST","local_path":"/v5/*","remote_address":"https://api-testnet.bybit.com","mode":"Transmit"}'  \
  127.0.0.1:1323/proxy

curl -X POST -H "Content-Type: application/json" \
  --data '{"category":"linear","method":"POST"}'  \
  127.0.0.1:1323/v5/order/create


# add transmit for ws

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"WS","method":"GET","local_path":"/v5/private","remote_address":"wss://stream-testnet.bybit.com/v5/private","mode":"Transmit"}' \
   127.0.0.1:1323/proxy

wscat -c 127.0.0.1:1323/v5/private

curl -X POST -H "Content-Type: application/json" \
  --data '{"remote_address":"wss://stream-testnet.bybit.com/v5/private"}' \
   127.0.0.1:1323/proxy/delete

# add mark for http
curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"HTTP","host":"api-testnet.bybit.com","path":"/v5/position/list","mark":"position","http_id":1}'  \
  127.0.0.1:1323/proxy/mark

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"HTTP","host":"api-testnet.bybit.com","path":"/v5/order/realtime","mark":"get_realtime_order","http_id":3}'  \
  127.0.0.1:1323/proxy/mark

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"HTTP","host":"api-testnet.bybit.com","path":"/v3/public/time","mark":"time","http_id":10}'  \
  127.0.0.1:1323/proxy/mark

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"HTTP","host":"api-testnet.bybit.com","path":"/v5/order/create","mark":"order","related_ws_url":"wss://stream-testnet.bybit.com/v5/private","http_id":15}'  \
  127.0.0.1:1323/proxy/mark


# add mark for ws
curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"WS","url":"wss://stream-testnet.bybit.com/v5/private","message_ids":[1,3],"mark":"auth","key_word":"auth"}'  \
  127.0.0.1:1323/proxy/mark

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"WS","url":"wss://stream-testnet.bybit.com/v5/private","message_ids":[4,5],"mark":"subscribe","key_word":"subscribe"}'  \
  127.0.0.1:1323/proxy/mark

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"WS","url":"wss://stream-testnet.bybit.com/v5/private","message_ids":[11],"mark":"order"}'  \
  127.0.0.1:1323/proxy/mark

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"WS","url":"wss://stream-testnet.bybit.com/v5/private","message_ids":[12],"mark":"order"}'  \
  127.0.0.1:1323/proxy/mark

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"WS","url":"wss://stream-testnet.bybit.com/v5/private","message_ids":[16],"mark":"order_wallet"}'  \
  127.0.0.1:1323/proxy/mark

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"WS","url":"wss://stream-testnet.bybit.com/v5/private","message_ids":[17,18],"mark":"ping","key_word":"ping"}'  \
  127.0.0.1:1323/proxy/mark


# ws replace from history
curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"WS","method":"GET","local_path":"/v5/private","remote_address":"wss://stream.bybit.com/v5/private","mode":"ReplaceWsFromHistory"}'  \
  127.0.0.1:1323/proxy


# http replace from history

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"HTTP","method":"GET","local_path":"/v5/market/time","remote_address":"https://api-testnet.bybit.com","mode":"ReplaceFromHistory","mark":"hello",
  "params":{"HTTP":{"retCode":1,"name":"$name"},"WS":{"ret_msg":"haha","name":"$name"}}}'  \
  127.0.0.1:1323/proxy

curl -v http://127.0.0.1:1323/v5/market/time?name=1

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"HTTP","method":"GET","local_path":"/v5/position/list","remote_address":"https://api-testnet.bybit.com","mode":"ReplaceFromHistory","mark":"position"}'  \
  127.0.0.1:1323/proxy

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"HTTP","method":"GET","local_path":"/v5/order/realtime","remote_address":"https://api-testnet.bybit.com","mode":"ReplaceFromHistory","mark":"get_realtime_order"}'  \
  127.0.0.1:1323/proxy

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"HTTP","method":"GET","local_path":"/v3/public/time","remote_address":"https://api-testnet.bybit.com","mode":"ReplaceFromHistory","mark":"time"}'  \
  127.0.0.1:1323/proxy

curl -X POST -H "Content-Type: application/json" \
  --data '{"proto":"HTTP","method":"POST","local_path":"/v5/order/create","remote_address":"https://api-testnet.bybit.com","mode":"ReplaceFromHistory","mark":"order"}'  \
  127.0.0.1:1323/proxy

# kill ws conns
curl -X POST -H "Content-Type: application/json" \
  --data '{"remote_address":"wss://stream-testnet.bybit.com/v5/private"}'  \
  127.0.0.1:1323/proxy/delete

curl -k -X POST -H "Content-Type: application/json" \
  --data '{"remote_address":"wss://stream-testnet.bybit.com/v5/private","conn_id":"YTMAmdKtYpEhAQCAskXhhZNu"}'  \
  https://127.0.0.1:1324/proxy/delete

curl -X POST -H "Content-Type: application/json" \
  127.0.0.1:1323/proxy/connections

# local records & debug
curl -X GET -H "Content-Type: application/json"  127.0.0.1:1323/proxy


