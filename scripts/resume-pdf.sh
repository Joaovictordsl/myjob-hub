#!/usr/bin/env bash
# Gera o PDF de um currículo montado, igual ao botão "Baixar PDF".
# Uso: scripts/resume-pdf.sh <id da vaga> <id do currículo> <nome do arquivo>
# Precisa do hub no ar (make run e make web). Os PDFs ficam em curriculos/, fora do Git.
set -euo pipefail

[[ $# -eq 3 && $1 =~ ^[0-9]+$ && $2 =~ ^[0-9]+$ && $3 =~ ^[A-Za-z0-9_-]+$ ]] || {
  echo "uso: $0 <id da vaga> <id do currículo> <nome sem espaços, acentos ou extensão>" >&2
  exit 2
}
chrome="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
hub="${HUB_URL:-http://localhost:5173}"
dir="$(cd "$(dirname "$0")/.." && pwd)/curriculos"
out="$dir/$3.pdf"
profile="$(mktemp -d)"
trap 'rm -rf "$profile"' EXIT
mkdir -p "$dir"
rm -f "$out"

curl -sf -o /dev/null "$hub/api/statuses" || { echo "o hub não está respondendo em $hub" >&2; exit 1; }
"$chrome" --headless=new --user-data-dir="$profile" --no-first-run --no-pdf-header-footer \
  --virtual-time-budget=8000 --print-to-pdf="$out" \
  "$hub/candidatar?vaga=$1&curriculo=$2" >/dev/null 2>&1 &
pid=$!
# O Chrome às vezes demora a sair depois de gravar o arquivo.
for _ in $(seq 60); do
  sleep 0.5
  if ! kill -0 "$pid" 2>/dev/null || [[ -s $out ]]; then break; fi
done
sleep 0.5
kill "$pid" 2>/dev/null || true
wait "$pid" 2>/dev/null || true
[[ -s $out ]] || { echo "o PDF não foi gerado" >&2; exit 1; }
echo "$out"
