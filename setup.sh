#!/bin/bash

# Define services
SERVICES=("gateway" "services/auth" "services/contact" "services/finance" "services/payable" "services/receivable")

echo "🔧 Setting up configuration files..."

# 1. Setup root .env
if [ ! -f .env ]; then
    echo "📄 Creating .env from .env.example..."
    cp .env.example .env
else
    echo "✅ .env already exists."
fi

# 2. Setup service config.yaml
for service in "${SERVICES[@]}"; do
    CONFIG_PATH="$service/config"
    if [ -d "$CONFIG_PATH" ]; then
        if [ ! -f "$CONFIG_PATH/config.yaml" ]; then
            if [ -f "$CONFIG_PATH/example_config.yaml" ]; then
                echo "📄 Creating $CONFIG_PATH/config.yaml..."
                cp "$CONFIG_PATH/example_config.yaml" "$CONFIG_PATH/config.yaml"
            else
                echo "⚠️ Warning: $CONFIG_PATH/example_config.yaml not found."
            fi
        else
            echo "✅ $CONFIG_PATH/config.yaml already exists."
        fi
    fi
done

echo "🚀 Setup complete! You can now run 'docker compose up -d --build'."
echo "💡 Once the services are up, you can optionally run 'bash ./test_api.sh' to test the API endpoints."
