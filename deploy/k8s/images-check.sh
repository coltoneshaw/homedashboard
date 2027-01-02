#!/bin/sh
# Checks that every image the Kubernetes manifests name exists in its registry.
# Asks for the manifest only (a HEAD request): nothing is pulled or run, and no
# secret is sent (ghcr.io answers an anonymous token for public images).
# Images with no real digest yet (the release placeholder) are skipped.
# Usage: images-check.sh < built-manifests.yaml
set -eu
imgs=$(sed -n -e 's/^[[:space:]]*-\{0,1\}[[:space:]]*image:[[:space:]]*//p' -e 's/^[[:space:]]*imageName:[[:space:]]*//p' | tr -d '"' | sort -u)
fail=0
for img in $imgs; do
	case "$img" in
	*REPLACE* | *sha256:0000000000000000000000000000000000000000000000000000000000000000*) echo "skip $img (placeholder)"; continue ;; esac
	host=${img%%/*}; rest=${img#*/}
	case "$rest" in *@*) name=${rest%%@*}; ref=${rest#*@} ;; *:*) name=${rest%%:*}; ref=${rest#*:} ;; *) name=$rest; ref=latest ;; esac
	# A digest in the tag too (tag@digest): check the digest, it is what runs.
	case "$ref" in *@*) ref=${ref#*@} ;; esac
	name=${name%%:*}
	tok=$(curl -fsS "https://$host/token?service=$host&scope=repository:$name:pull" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
	code=$(curl -s -o /dev/null -w '%{http_code}' -I -H "Authorization: Bearer $tok" \
		-H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json' \
		"https://$host/v2/$name/manifests/$ref")
	if [ "$code" = 200 ]; then echo "ok   $img"; else echo "MISSING ($code) $img"; fail=1; fi
done
exit $fail
