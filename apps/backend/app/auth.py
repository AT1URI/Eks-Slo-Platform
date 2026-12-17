import hmac
from functools import wraps
from flask import current_app, jsonify, request


def require_admin_token(fn):
    """Enforce constant-time Bearer token authentication on mutating admin routes."""

    @wraps(fn)
    def wrapper(*args, **kwargs):
        expected = current_app.config.get("ADMIN_API_TOKEN", "")
        if not expected:
            return jsonify({"error": "Admin API authentication is not configured"}), 503

        auth_header = request.headers.get("Authorization", "")
        if not auth_header.startswith("Bearer "):
            return jsonify({"error": "Missing Bearer authorization token"}), 401

        provided = auth_header[len("Bearer "):].strip()
        if not hmac.compare_digest(provided, expected):
            return jsonify({"error": "Invalid authorization token"}), 403

        return fn(*args, **kwargs)

    return wrapper
