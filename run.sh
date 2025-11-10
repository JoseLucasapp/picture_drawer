set -euo pipefail

TARGET="assets/Neymar.png"
SOURCE="assets/Brasil.png"
OUT_IMAGE="out/result.png"
OUT_GIF="out/result.gif"
WIDTH=768
HEIGHT=768
METRIC="luma"
GIF_FRAMES=80
GIF_DELAY_MS=120
BUILD=false
APP_NAME="picture_drawer"
BIN_DIR="bin"

need() {
  command -v "$1" >/dev/null 2>&1 || { echo "error: '$1' not found in PATH"; exit 1; }
}

detect_entry() {
  if [[ -d "cmd" ]] && ls cmd/*.go >/dev/null 2>&1; then
    echo "./cmd"
  else
    echo "."
  fi
}

ensure_go_mod() {
  if [[ ! -f "go.mod" ]]; then
    echo "error: go.mod not found in $(pwd). Run 'go mod init <module>' first."
    exit 1
  fi
}

main() {
  need go
  ensure_go_mod

  [[ -n "${TARGET}" ]] || { echo "error: TARGET is empty in CONFIG"; exit 1; }
  [[ -n "${SOURCE}" ]] || { echo "error: SOURCE is empty in CONFIG"; exit 1; }
  [[ -f "${TARGET}" ]] || { echo "error: TARGET not found: ${TARGET}"; exit 1; }
  [[ -f "${SOURCE}" ]] || { echo "error: SOURCE not found: ${SOURCE}"; exit 1; }
  [[ -n "${OUT_IMAGE}" ]] || { echo "error: OUT_IMAGE is empty in CONFIG"; exit 1; }

  mkdir -p "$(dirname "${OUT_IMAGE}")"
  if [[ -n "${OUT_GIF}" ]]; then
    mkdir -p "$(dirname "${OUT_GIF}")"
  fi

  ENTRY_DIR="$(detect_entry)"
  echo ">> entrypoint: ${ENTRY_DIR}"

  echo ">> tidying modules"
  go mod tidy

  echo ">> ensuring golang.org/x/image is available (if used)"
  go get golang.org/x/image@latest >/dev/null 2>&1 || true

ARGS=(
  "-target" "${TARGET}"
  "-source" "${SOURCE}"
  "-out" "${OUT_IMAGE}"
  "-w" "${WIDTH}"
  "-h" "${HEIGHT}"
  "-metric" "lab"
  "-point" "2"
)

  if [[ -n "${OUT_GIF}" ]]; then
    ARGS+=("-gif" "${OUT_GIF}" "-frames" "${GIF_FRAMES}" "-delay" "${GIF_DELAY_MS}")
  fi

  if [[ "${BUILD}" == "true" ]]; then
    mkdir -p "${BIN_DIR}"
    echo ">> building binary: ${BIN_DIR}/${APP_NAME}"
    go build -o "${BIN_DIR}/${APP_NAME}" "${ENTRY_DIR}"
    echo ">> running binary"
    "${BIN_DIR}/${APP_NAME}" "${ARGS[@]}"
  else
    echo ">> running via 'go run ${ENTRY_DIR}'"
    go run "${ENTRY_DIR}" "${ARGS[@]}"
  fi

  echo ">> done."
}

main


# Linux/macOS:
#   go run ./cmd \
#     -target assets/obama.png \
#     -source assets/manga.png \
#     -out out/result.png \
#     -w 1024 -h 1024 \
#     -metric luma \
#     -gif out/result.gif -frames 75 -delay 110 -point 2
#
# Windows (PowerShell):
#   go run .\cmd `
#     -target assets/obama.png `
#     -source assets/manga.png `
#     -out out\result.png `
#     -w 1024 -h 1024 `
#     -metric luma `
#     -gif out\result.gif -frames 75 -delay 110 -point 2
#
# Windows (CMD):
#   go run .\cmd -target assets\obama.png -source assets\manga.png -out out\result.png -w 1024 -h 1024 -metric luma -gif out\result.gif -frames 75 -delay 110 -point 2