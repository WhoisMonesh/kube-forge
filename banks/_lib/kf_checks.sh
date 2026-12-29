# Sourced helper library for kube-forge behavioral check scripts.
# All helpers normalize Kubernetes units and compare sets without substring bugs.

kf_milli_cpu() {
  case "${1:-}" in
    *m) printf '%s' "${1%m}" ;;
    "") printf '' ;;
    *) awk -v v="$1" 'BEGIN{printf "%d", v * 1000}' ;;
  esac
}

kf_mib() {
  case "${1:-}" in
    *Mi) printf '%s' "${1%Mi}" ;;
    *Gi) awk -v v="${1%Gi}" 'BEGIN{printf "%d", v * 1024}' ;;
    *Ki) awk -v v="${1%Ki}" 'BEGIN{printf "%d", v / 1024}' ;;
    "") printf '' ;;
    *) printf 'invalid' ;;
  esac
}

kf_has_exact_word() {
  local want="$2" item
  for item in ${1:-}; do
    [ "$item" = "$want" ] && return 0
  done
  return 1
}

kf_same_lines_sorted() {
  local got want
  got="$(printf '%s\n' "${1:-}" | grep -v '^$' | sort)"
  want="$(printf '%s\n' "${2:-}" | grep -v '^$' | sort)"
  [ "$got" = "$want" ]
}

kf_assert_jsonpath_eq() {
  local ns="$1" res="$2" jp="$3" want="$4" got
  got="$(kubectl -n "$ns" get "$res" -o "jsonpath=${jp}" 2>/dev/null || true)"
  if [ "$got" != "$want" ]; then
    echo "FAIL: ${res} ${jp} = '${got}', want '${want}'" >&2
    return 1
  fi
  return 0
}

kf_assert_http_ok() {
  local ns="$1" from="$2" url="$3"
  kubectl -n "$ns" exec "$from" -- wget -qO- -T 3 "$url" >/dev/null 2>&1
}

kf_assert_http_blocked() {
  local ns="$1" from="$2" url="$3"
  ! kubectl -n "$ns" exec "$from" -- wget -qO- -T 2 "$url" >/dev/null 2>&1
}
