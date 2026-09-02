user:
	docker compose exec quarterdeck  quarterdeck createuser -n "$(n)" -e "$(e)"

coffer:
	go build -o tmp/bin/endeavor ./cmd/endeavor
	mkdir -p tmp/coffer
	./tmp/bin/endeavor coffer generate \
  --output ./tmp/coffer/default.pem \
  --namespace "" \
  --print-env