#!/bin/bash

echo "重新打包服务"

go build -gcflags=all="-N -l" -o minus_server_api

rm -rf /data/minus_server/bin/minus_server_api
cp minus_server_api /data/minus_server/bin/minus_server_api

echo "打包完成"

# lsof -i:10850 | grep -v PID | awk '{print $2}'