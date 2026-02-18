#!/bin/bash
set -e

BINARY_NAME="gogent"
CMD_DIR="cmd/gogent"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"

echo "Building $BINARY_NAME..."
go build -o "$BINARY_NAME" "./$CMD_DIR"

echo "Installing to $INSTALL_DIR..."
sudo mv "$BINARY_NAME" "$INSTALL_DIR/$BINARY_NAME"
sudo chmod +x "$INSTALL_DIR/$BINARY_NAME"

echo "Done. Run 'gogent --help' to get started."
