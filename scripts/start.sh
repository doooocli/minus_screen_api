#!/bin/bash

dst=/data/minus_screen/bin
filename=./xx
port=10860

cd $dst

if [ -e $filename ]; then

  chmod +x $filename && nohup $filename &
  if [ $? -eq 0 ]; then
    sleep 1
    lsof -i:$port | grep -v PID | awk '{print $2}'
    echo "启动成功！"
  else
    echo "启动失败！"
  fi

else
  echo "文件不存在！"
fi
