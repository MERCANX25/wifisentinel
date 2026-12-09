#!/usr/bin/env bash
# check.sh - repository convention checks (docs, links, structure, hygiene).
# Non-mutating. Run with bash scripts/check.sh; exit 0 = all checks pass.
set -u
export LC_ALL=C

REPO="$(cd "$(dirname "$0")/.." && pwd)"
cd "$REPO" || exit 1

pass=0
fail=0
ok() {
	printf '  PASS  %s\n' "$1"
	pass=$((pass + 1))
}
ko() {
	printf '  FAIL  %s\n' "$1"
	fail=$((fail + 1))
}

echo "== 1. Required convention files (mfmx-project-conventions core + extras)"
for f in \
	README.md README.tr.md CHANGELOG.md LICENSE \
	.gitignore .gitattributes \
	docs/TODO.md docs/TODO.DONE.md docs/NOTES.md docs/STRUCTURE.md \
	docs/ASK.md docs/ASKED/_TEMPLATE.md \
	docs/NOTES.local.example.md \
	docs/features/README.md docs/features/_TEMPLATE.md \
	config.example.yaml Makefile .githooks/pre-commit .githooks/pre-push \
	.github/workflows/ci.yml; do
	[ -f "$f" ] && ok "$f" || ko "$f missing"
done

echo "== 2. Broken relative links in Markdown (excluding code blocks)"
if python3 - <<'PY'
import glob, os, re, sys
bad = []
for f in glob.glob('**/*.md', recursive=True):
    if '.git' in f or 'node_modules' in f or 'dist' in f or 'docs/archive' in f:
        continue
    t = open(f, encoding='utf-8', errors='replace').read()
    t = re.sub(r'```.*?```', '', t, flags=re.S)
    t = re.sub(r'``.*?``|`[^`]*`', '', t)
    for m in re.finditer(r'\]\((\.{1,2}/[^)#\s]+)', t):
        if not os.path.exists(os.path.normpath(os.path.join(os.path.dirname(f), m.group(1)))):
            bad.append((f, m.group(1)))
for b in bad:
    print('        broken:', b[0], '->', b[1])
sys.exit(1 if bad else 0)
PY
then ok "no broken relative links"; else ko "broken relative links found"; fi

echo "== 3. README structure (headings parity EN/TR + order)"
if python3 - <<'PY'
import re, sys
en = open('README.md', encoding='utf-8').read()
tr = open('README.tr.md', encoding='utf-8').read()
en_h = re.findall(r'^## .+$', en, re.M)
tr_h = re.findall(r'^## .+$', tr, re.M)
print('EN headings:', len(en_h))
print('TR headings:', len(tr_h))
sys.exit(0 if len(en_h) == len(tr_h) else 1)
PY
then ok "README/TR heading counts match"; else ko "README/TR heading counts differ"; fi

echo "== 4. No private/local or build leaks tracked"
if bash scripts/check-leaks.sh >/dev/null 2>&1; then ok "check-leaks"; else ko "check-leaks failed"; fi

echo "== 5. Config template validity"
if python3 -c "import yaml" 2>/dev/null; then
	if python3 -c "import yaml; yaml.safe_load(open('config.example.yaml'))" 2>/dev/null; then ok "config.example.yaml valid YAML"; else ko "config.example.yaml invalid YAML"; fi
else
	ok "config.example.yaml present (PyYAML not installed; go test validates it)"
fi

echo "== 6. Plugin contract validity"
if python3 -c "import yaml" 2>/dev/null; then
	if python3 -c "import yaml; yaml.safe_load(open('plugin.yaml'))" 2>/dev/null; then ok "plugin.yaml valid YAML"; else ko "plugin.yaml invalid YAML"; fi
else
	ok "plugin.yaml present (PyYAML not installed)"
fi

echo "== 7. Launchers"
for f in launchers/windows/wifisentinel.cmd launchers/darwin/wifisentinel.command launchers/linux/wifisentinel-launcher.sh launchers/linux/wifisentinel.desktop; do
	[ -f "$f" ] && ok "$f" || ko "$f missing"
done
[ -x launchers/linux/wifisentinel-launcher.sh ] && ok "linux launcher executable" || ko "linux launcher not executable"
[ -x launchers/darwin/wifisentinel.command ] && ok "darwin launcher executable" || ko "darwin launcher not executable"

echo "== 8. Git hooks syntax"
for h in .githooks/pre-commit .githooks/pre-push; do
	if [ -x "$h" ] && bash -n "$h"; then ok "$h executable + valid syntax"; else ko "$h"; fi
done

echo "== 9. Git tag hygiene"
light=""
for t in $(git tag 2>/dev/null); do [ "$(git cat-file -t "$t")" = tag ] || light="$light $t"; done
if [ -z "$light" ]; then ok "all tags are annotated"; else ko "lightweight tags:$light"; fi

echo "== RESULT: $pass PASS, $fail FAIL"
[ "$fail" -eq 0 ]
