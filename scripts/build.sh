#!/bin/bash

echo "重新打包服务"

go build -gcflags=all="-N -l" -o minus_server_report ../main.go

rm -rf /data/minus_screen/bin/minus_server_report
cp minus_server_report /data/minus_screen/bin/minus_server_report

echo "打包完成"

echo "执行文件已复制到 /data/minus_screen/bin/minus_server_report"

# lsof -i:10850 | grep -v PID | awk '{print $2}'
