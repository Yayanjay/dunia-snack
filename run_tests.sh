#!/usr/bin/env bash
set -e

echo "=== Running Go Unit & Edge Case Test Suite ==="
cd backend
go test -v ./...

echo ""
echo "=== Running Frontend Production Build Check ==="
cd ../frontend
pnpm build

echo ""
echo "=== Running End-to-End Acceptance & Security Audit Suite ==="
cd ..
python3 test_acceptance_and_audit.py
