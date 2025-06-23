#!/bin/bash

echo "重新打包服务"

go build -gcflags=all="-N -l" -o minus_server_api ../main.go

rm -rf /data/minus_screen/bin/minus_server_api
cp minus_server_api /data/minus_screen/bin/minus_server_api

echo "打包完成"

echo "执行文件已复制到 /data/minus_screen/bin/minus_server_api"

# lsof -i:10850 | grep -v PID | awk '{print $2}'
