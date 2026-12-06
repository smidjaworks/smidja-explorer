/^OUT/ {sec="OUT"; next}
/^IN/ {sec="IN"; next}
/^  \[/ { cat=$1; grp=$2; n=$3; keep=0
  if (sec=="OUT" && cat!="[below]") { printf "\n- uses of %s %s %s:", (cat=="[feature]"?"feature":"stays"), grp, n; keep=1; mode="out"; first=1 }
  else if (sec=="IN" && cat=="[feature]") { printf "\n- used by feature %s %s:", grp, n; keep=1; mode="in"; first=1 }
  else if (sec=="IN" && cat=="[stays]") { printf "\n- used by %s %s, export only:", grp, n; keep=1; mode="exp"; first=1 }
  else if (sec=="IN" && cat=="[below]") { printf "\n- used by %s (steps 4 to 9 cut it): %s", grp, substr($0, index($0,":")+2); keep=0 }
  next }
/^      / { if (keep) { split($0, p, "  <- "); gsub(/^ +/, "", p[1]); if (mode=="exp") printf "%s`%s`", (first?" ":", "), p[1]; else printf "%s`%s` (%s)", (first?" ":", "), p[1], p[2]; first=0 } }
END { print "" }
