#!/bin/sh
# Run once in a fresh client. No payload, PCAP or keys leave the pod.
set -eu
server=$1
port=$2
(
  sleep 2
  curl -fsS --noproxy '*' --max-time 6 http://echo:8080/ > /tmp/response
) &
request=$!
# One direction only, restricted to this server IP and single service port.
# Decode in memory. An HRR has selected_group, not a key_share entry.
timeout 10 tcpdump -p -n -i eth0 -U -w - "src host $server and tcp src port $port" |
  tshark -n -r - -d "tcp.port==$port,tls" \
    -Y 'tls.handshake.type == 2 && tls.handshake.extensions_key_share_group' \
    -T fields -e tls.handshake.extensions.supported_version -e tls.handshake.extensions_key_share_group
wait "$request"
grep -qx kubepqc-mesh-ok /tmp/response
