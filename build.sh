#! /bin/bash

# Build web UI
cd /home/zyw/go/webserver/web
go install
cp /home/zyw/go/bin/web /home/zyw/go/video_server_web_ui/
cp -R /home/zyw/go/webserver/templates /home/zyw/go//video_server_web_ui/