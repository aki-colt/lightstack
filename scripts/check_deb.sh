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
dpkg-query -W -f='${db:Status-Status} ${Package}\n' > server-packages
grep -Fxq 'installed lightstack-server' server-packages
if grep -E '^installed (libgtk-?[0-9]|libwebkit|gstreamer1\.0|libgst)' server-packages; then
    echo 'Unexpected desktop or media runtime in Server installation' >&2
    exit 1
fi
echo 'Server-only package closure has no GTK, WebKit or GStreamer'
apt-get install -y -qq --no-install-recommends /packages/*-client.deb
# Verify the actual APT closure before installing any diagnostic tools.
test "$(dpkg-query -W -f='${db:Status-Status}' libgtk-4-1)" = installed
gtk_version=$(dpkg-query -W -f='${Version}' libgtk-4-1)
echo "Client runtime before diagnostics: libgtk-4-1 $gtk_version"
dpkg --compare-versions "$gtk_version" ge 4.14
ldconfig -p | grep -F 'libgtk-4.so.1 '
dpkg-query -W -f='${db:Status-Status} ${Package}\n' > client-packages
grep -Fxq 'installed lightstack-client' client-packages
if grep -E '^installed libwebkit' client-packages; then
    echo 'Unexpected WebKit dependency in native Client installation' >&2
    exit 1
fi
echo 'Native Client package closure has no WebKit'
lightstack --help >/dev/null
test -x /usr/bin/lightstack-desktop
for package in gstreamer1.0-plugins-base gstreamer1.0-plugins-good gstreamer1.0-libav; do
    dpkg-query -W -f='${Status}' "$package" | grep -q 'install ok installed'
done
if [ "${1:-}" = "--runtime-only" ]; then exit 0; fi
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
