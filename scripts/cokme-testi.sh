#!/usr/bin/env bash
set -euo pipefail

KOORD_HOST="${KOORD_HOST:-127.0.0.1}"
KOORD_PORT="${KOORD_PORT:-7000}"
HEDEF_DUGUM="${HEDEF_DUGUM:-vektor-deposu-dugum-3}"
OK_DOSYA=$(mktemp)
trap 'rm -f "$OK_DOSYA"' EXIT

gonder() {
  printf '%s\nQUIT\n' "$1" | nc -w 5 "$KOORD_HOST" "$KOORD_PORT" 2>/dev/null | tr -d '\r' | grep -v '^BYE$' || true
}

echo "==> T2 testi basliyor..."
T2_OK=0
T2_IDLER=()
for i in $(seq 5001 5100); do
  yanit=$(gonder "ADD $i Bu bir T2 test metnidir numara $i")
  if [[ "$yanit" == OK* ]]; then
    T2_IDLER+=("$i")
    T2_OK=$((T2_OK + 1))
  fi
done

docker kill -s KILL "$HEDEF_DUGUM" >/dev/null
sleep 4

T2_HATA=()
if [[ ${#T2_IDLER[@]} -gt 0 ]]; then
  for id in "${T2_IDLER[@]}"; do
    yanit=$(gonder "GET $id")
    if [[ "$yanit" == ERROR* ]] || [[ -z "$yanit" ]]; then
      T2_HATA+=("$id")
    fi
  done
fi

for i in $(seq 1 5); do
  yanit=$(gonder "ASK 3 T2 test metni")
  if [[ "$yanit" == ERROR* ]] || [[ -z "$yanit" ]]; then
    T2_HATA+=("ASK-$i")
  fi
done

docker start "$HEDEF_DUGUM" >/dev/null
sleep 5

if [[ ${#T2_HATA[@]} -eq 0 && $T2_OK -gt 0 ]]; then
  echo "T2 (1 dugum kill -9, $T2_OK GET + 5 ASK):  GECTI"
else
  echo "T2 (1 dugum kill -9, $T2_OK GET + 5 ASK):  KALDI  (hata sayisi: ${#T2_HATA[@]})"
fi

echo "==> T3 testi basliyor..."
(
  for i in $(seq 6001 6200); do
    yanit=$(gonder "ADD $i Yuk altinda test kaydi $i")
    if [[ "$yanit" == OK* ]]; then
      echo "$i" >> "$OK_DOSYA"
    fi
  done
) &
YUK_PID=$!

sleep 1
docker kill -s KILL "$HEDEF_DUGUM" >/dev/null
sleep 2
docker start "$HEDEF_DUGUM" >/dev/null

wait "$YUK_PID"
sleep 4

T3_EKSIK=()
while IFS= read -r id; do
  [[ -z "$id" ]] && continue
  yanit=$(gonder "GET $id")
  if [[ "$yanit" == ERROR* ]] || [[ -z "$yanit" ]]; then
    T3_EKSIK+=("$id")
  fi
done < "$OK_DOSYA"

if [[ ${#T3_EKSIK[@]} -eq 0 && -s "$OK_DOSYA" ]]; then
  echo "T3 (yuk altinda kill -9 ve yeniden baslatma): GECTI"
else
  echo "T3 (yuk altinda kill -9 ve yeniden baslatma): KALDI  (OK almis ${#T3_EKSIK[@]} id okunamadi: ${T3_EKSIK[*]:-yok})"
fi
