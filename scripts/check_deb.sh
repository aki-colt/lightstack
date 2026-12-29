#!/bin/sh
# Run only in a disposable container with the built packages mounted read-only.
set -eu
test -f /.dockerenv
cd /tmp
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends /packages/*-server.deb
test -x /usr/bin/lightstack-server
test ! -e /usr/bin/lightstack
test ! -e /usr/bin/lightstack-desktop
if dpkg-query -W gstreamer1.0-libav >/dev/null 2>&1; then exit 1; fi
apt-get install -y -qq --no-install-recommends /packages/*-client.deb
lightstack --help >/dev/null
test -x /usr/bin/lightstack-desktop
for package in gstreamer1.0-plugins-base gstreamer1.0-plugins-good gstreamer1.0-libav; do
    dpkg-query -W -f='${Status}' "$package" | grep -q 'install ok installed'
done
apt-get install -y -qq --no-install-recommends gstreamer1.0-tools ffmpeg
for element in playbin appsink souphttpsrc qtdemux avdec_h264 avdec_aac; do
    gst-inspect-1.0 --exists "$element"
done
ffmpeg -nostdin -loglevel error -f lavfi -i color=s=320x240:r=24:d=65 \
    -f lavfi -i anullsrc=r=48000:cl=stereo -t 65 -c:v libx264 -pix_fmt yuv420p \
    -c:a aac -movflags +faststart demo.mp4
timeout 60 gst-launch-1.0 -q filesrc location=demo.mp4 ! qtdemux name=demux \
    demux.video_0 ! queue ! avdec_h264 ! fakesink sync=false \
    demux.audio_0 ! queue ! avdec_aac ! fakesink sync=false
echo 'H.264 video and AAC audio decoded'
