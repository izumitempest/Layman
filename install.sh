#!/usr/bin/env bash
# Layman / DVN toolchain — Unix installer
# Installs the layman CLI to /usr/local/bin (local build or GitHub release).

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
BOLD='\033[1m'
NC='\033[0m'

echo -e "${BLUE}==============================================${NC}"
echo -e "${BOLD}Layman installation${NC}"
echo -e "${BLUE}==============================================${NC}"

OS="$(uname -s)"
ARCH="$(uname -m)"

case "${OS}" in
    Linux*)  PLATFORM="linux" ;;
    Darwin*) PLATFORM="macos" ;;
    *)       echo -e "${RED}Unsupported OS: ${OS}${NC}"; exit 1 ;;
esac

# Release artifacts use x86_64 names (see .github/workflows/release.yml)
case "${ARCH}" in
    x86_64|amd64)  RELEASE_ARCH="x86_64" ;;
    arm64|aarch64) RELEASE_ARCH="aarch64" ;;
    *)             echo -e "${RED}Unsupported architecture: ${ARCH}${NC}"; exit 1 ;;
esac

# Release artifacts: layman-{linux|macos}-{x86_64|aarch64}

GITHUB_REPO="${LAYMAN_GITHUB_REPO:-layman-lang/layman}"
ARTIFACT="layman-${PLATFORM}-${RELEASE_ARCH}"
DOWNLOAD_URL="https://github.com/${GITHUB_REPO}/releases/latest/download/${ARTIFACT}"
LOCAL_BINARY="./layman"
INSTALL_DIR="/usr/local/bin"

echo -e "• Platform: ${BOLD}${PLATFORM} (${ARCH})${NC}"

if [[ -f "${LOCAL_BINARY}" ]]; then
    echo -e "• Installing local binary: ${BOLD}${LOCAL_BINARY}${NC}"
    sudo cp "${LOCAL_BINARY}" "${INSTALL_DIR}/layman"
    sudo chmod +x "${INSTALL_DIR}/layman"
else
    echo -e "• Downloading: ${BLUE}${DOWNLOAD_URL}${NC}"
    TEMP_FILE="$(mktemp)"
    if command -v curl >/dev/null 2>&1; then
        curl -fsSL -o "${TEMP_FILE}" "${DOWNLOAD_URL}"
    elif command -v wget >/dev/null 2>&1; then
        wget -qO "${TEMP_FILE}" "${DOWNLOAD_URL}"
    else
        echo -e "${RED}curl or wget is required.${NC}"
        exit 1
    fi
    sudo install -m 755 "${TEMP_FILE}" "${INSTALL_DIR}/layman"
    rm -f "${TEMP_FILE}"
fi

echo -e "\n${GREEN}==============================================${NC}"
echo -e "${BOLD}Installation complete.${NC}"
echo -e "Requires Go on PATH for: ${BLUE}layman run${NC} and ${BLUE}layman build${NC}"
echo -e "Try: ${BLUE}layman run tests/hello.dvn${NC}"
echo -e "${GREEN}==============================================${NC}"
