BINARY_NAME=backup-orchestrator
INSTALL_PATH=/usr/local/bin
CONFIG_DIR=/etc/backup-orchestrator
SERVICE_FILE=config/backup-orchestrator.service

build:
	go build -o $(BINARY_NAME) ./cmd/orchestrator

install: build
	@if [ ! -f config/.env ];then \
		echo "Error: config/.env file does not exists. Please create if before installing."; \
		exit 1; \
	fi
	sudo cp $(BINARY_NAME) $(INSTALL_PATH)/
	sudo mkdir -p $(CONFIG_DIR)
	sudo cp config/config.yaml $(CONFIG_DIR)/config.yaml
	sudo cp config/.env $(CONFIG_DIR)/.env
	sudo mkdir -p /var/log/backup-orchestrator
	sudo mkdir -p /var/run/backup-orchestrator
	sudo cp $(SERVICE_FILE) /etc/systemd/system/
	sudo systemctl daemon-reload
	sudo systemctl enable $(BINARY_NAME)
	@echo "Installed. Your credentials has been copied to /etc/backup-orchestrator/.env"
	@echo "Then run: sudo systemctl start $(BINARY_NAME)"

dev-setup:
	mkdir -p backup-orchestrator.lock/
	mkdir -p logs/
	@echo "Dev directories created"

uninstall:
	sudo systemctl stop $(BINARY_NAME) || true
	sudo systemctl disable $(BINARY_NAME) || true
	sudo rm -rf /etc/systemd/system/$(SERVICE_FILE)
	sudo rm -rf $(INSTALL_PATH)/$(BINARY_NAME)
	sudo systemctl daemon-reload
