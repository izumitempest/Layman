#!/usr/bin/env bash
# Layman Programming Language - Elegant Unix Installer
# Sets up Layman as a standalone system-wide command globally.

set -e

# Visual colors
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
BOLD='\033[1m'
NC='\033[0m' # No Color

echo -e "${BLUE}==============================================${NC}"
echo -e "${BOLD}📥 Layman Standalone global installation beginning...${NC}"
echo -e "${BLUE}==============================================${NC}"

# Detect OS
OS="$(uname -s)"
ARCH="$(uname -m)"

case "${OS}" in
    Linux*)     PLATFORM="linux";;
    Darwin*)    PLATFORM="macos";;
    *)          echo -e "${RED}❌ Unsupported Operating System: ${OS}${NC}"; exit 1;;
esac

echo -e "• Detected Platform: ${BOLD}${PLATFORM} (${ARCH})${NC}"

# Placeholder version and download URL (User will replace with their GitHub Repo path)
GITHUB_REPO="layman-lang/layman"
VERSION="latest"
DOWNLOAD_URL="https://github.com/${GITHUB_REPO}/releases/${VERSION}/download/layman-${PLATFORM}-${ARCH}"

# Fallback/Local packaging copy check
LOCAL_BINARY="./layman"
INSTALL_DIR="/usr/local/bin"

if [ -f "${LOCAL_BINARY}" ]; then
    echo -e "• Found local Nuitka compiled binary: ${BOLD}${LOCAL_BINARY}${NC}"
    echo -e "• Copying local binary directly to system path..."
    sudo cp "${LOCAL_BINARY}" "${INSTALL_DIR}/layman"
    sudo chmod +x "${INSTALL_DIR}/layman"
else
    echo -e "• Fetching latest release binary from: ${BLUE}${DOWNLOAD_URL}${NC}"
    TEMP_FILE=$(mktemp)
    
    # Try curl or wget
    if command -v curl >/dev/null 2>&1; then
        curl -fsSL -o "${TEMP_FILE}" "${DOWNLOAD_URL}"
    elif command -v wget >/dev/null 2>&1; then
        wget -qO "${TEMP_FILE}" "${DOWNLOAD_URL}"
    else
        echo -e "${RED}❌ Error: curl or wget is required to fetch Layman package.${NC}"
        exit 1
    fi
    
    echo -e "• Writing binary to ${INSTALL_DIR}/layman..."
    sudo mv "${TEMP_FILE}" "${INSTALL_DIR}/layman"
    sudo chmod +x "${INSTALL_DIR}/layman"
fi

echo -e "\n${GREEN}==============================================${NC}"
echo -e "${BOLD}✅ Installation complete!${NC}"
echo -e "Layman is now installed globally."
echo -e "Run it anywhere: ${BLUE}layman [script.dvn]${NC}"
echo -e "${GREEN}==============================================${NC}"
