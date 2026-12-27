#!/bin/sh
# Construieste MONGODB_URI din secret, apoi porneste scriptul din kit (nemodificat).
set -eu
if [ -n "${MONGO_APP_PASSWORD_FILE:-}" ]; then
  password=$(cat "$MONGO_APP_PASSWORD_FILE")
  export MONGODB_URI="mongodb://${MONGO_APP_USERNAME}:${password}@mongodb:27017/${MONGO_DB_NAME}?authSource=${MONGO_DB_NAME}&directConnection=true"
fi
exec /opt/ssh-executor/run-with.sh "$@"