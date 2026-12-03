#!/bin/bash
set -e

echo "[1/3] Dang build giao dien Svelte..."
cd frontend
npm install
npm run build
cd ..

echo "[2/3] Dang bien dich chéo sang Windows (.exe)..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o QuanLyPhep.exe ./cmd/server

echo "[3/3] HOAN TAT! File QuanLyPhep.exe da san sang."
