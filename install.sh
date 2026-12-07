# !/bin/bash

reset="\033[0m"
bold="\033[1m"
color_green="\033[32m"
color_red="\033[31m"

tempPath="/tmp/see"
installPath="$HOME/.local/bin"
cpuArch=$(uname -i)
targetArch=""

if [ ! -d "$tempPath" ]; then
    mkdir "$tempPath"
fi

if [ ! -d "$installPath" ]; then
    mkdir "$installPath"
fi

if [ $cpuArch = "x86_64" ]; then
    echo "Detected amd64 architecture"
    targetArch="amd64"
else
    echo "Detected arm64 architecture"
    targetArch="arm64"
fi

echo "Downloading update files"
curl -fsSLo "$tempPath/see_$targetArch" "https://github.com/jcf-junior/see/releases/latest/download/see_linux_$targetArch"

chmod +x "$tempPath/see_$targetArch"

echo "Copying see to $installPath"
cp "$tempPath/see_$targetArch" "$installPath/see"

if "$installPath/see" -v > /dev/null 2>&1; then

    echo "see installed successfully!"

    if ! see -v > /dev/null 2>&1; then
        echo "/.local/bin is not in your PATH. You must add it manually"
    fi

else
    echo "Something went wrong:"
    echo $(see -v)
fi

if [ -d "$tempPath" ]; then
    rm -rf /tmp/see
fi