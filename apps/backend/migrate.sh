#!/usr/bin/env bash
set -euo pipefail

export FLASK_APP="${FLASK_APP:-run.py}"

echo "Running database schema initialization and migrations..."
if [ ! -d "migrations" ]; then
    flask db init
fi

flask db upgrade || true
flask db migrate -m "Auto-generated migration" || true
flask db upgrade

echo "Seeding initial baseline topics if empty..."
python seed_data.py
echo "Migration job completed cleanly."
