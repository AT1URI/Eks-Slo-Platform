import json
import logging
import time
from flask import Flask, g, jsonify, request
from flask_cors import CORS
from flask_migrate import Migrate
from prometheus_client import CONTENT_TYPE_LATEST, Counter, Histogram, generate_latest
from sqlalchemy import text

from .config import Config
from .models import db
from .routes import api_bp, quiz_bp, topic_bp

migrate = Migrate()

REQUEST_COUNT = Counter(
    "http_requests_total",
    "Total HTTP requests processed",
    ["method", "endpoint", "status"],
)
REQUEST_LATENCY = Histogram(
    "http_request_duration_seconds",
    "HTTP request latency in seconds",
    ["method", "endpoint"],
    buckets=(0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0),
)


class JsonLogFormatter(logging.Formatter):
    """Structured JSON formatter with optional OpenTelemetry trace correlation."""

    def format(self, record):
        payload = {
            "timestamp": self.formatTime(record, "%Y-%m-%dT%H:%M:%S%z"),
            "level": record.levelname,
            "logger": record.name,
            "message": record.getMessage(),
        }
        for field in ("method", "path", "status", "duration_ms", "trace_id", "span_id"):
            if hasattr(record, field):
                payload[field] = getattr(record, field)
        return json.dumps(payload)


def _configure_logging():
    handler = logging.StreamHandler()
    handler.setFormatter(JsonLogFormatter())
    root_logger = logging.getLogger("eks_slo_backend")
    root_logger.handlers.clear()
    root_logger.addHandler(handler)
    root_logger.setLevel(logging.INFO)
    return root_logger


def _configure_otel(app):
    endpoint = app.config.get("OTEL_EXPORTER_OTLP_ENDPOINT", "")
    if not endpoint:
        return
    try:
        from opentelemetry import trace
        from opentelemetry.exporter.otlp.proto.grpc.trace_exporter import (
            OTLPSpanExporter,
        )
        from opentelemetry.instrumentation.flask import FlaskInstrumentor
        from opentelemetry.instrumentation.sqlalchemy import SQLAlchemyInstrumentor
        from opentelemetry.sdk.resources import Resource
        from opentelemetry.sdk.trace import TracerProvider
        from opentelemetry.sdk.trace.export import BatchSpanProcessor

        resource = Resource.create(
            {"service.name": app.config.get("OTEL_SERVICE_NAME", "eks-slo-backend")}
        )
        provider = TracerProvider(resource=resource)
        provider.add_span_processor(
            BatchSpanProcessor(OTLPSpanExporter(endpoint=endpoint, insecure=True))
        )
        trace.set_tracer_provider(provider)
        FlaskInstrumentor().instrument_app(app)
        with app.app_context():
            SQLAlchemyInstrumentor().instrument(engine=db.engine)
    except Exception as exc:  # pragma: no cover - optional cluster exporter
        app.logger.warning("OpenTelemetry setup skipped: %s", exc)


def create_app(config_class=Config):
    app = Flask(__name__)
    app.config.from_object(config_class)
    logger = _configure_logging()

    allowed = app.config.get("ALLOWED_ORIGINS", "")
    if allowed:
        origins = [o.strip() for o in allowed.split(",") if o.strip()]
        CORS(app, origins=origins)
    else:
        CORS(app)

    db.init_app(app)
    migrate.init_app(app, db)

    app.register_blueprint(topic_bp)
    app.register_blueprint(quiz_bp)
    app.register_blueprint(api_bp)

    _configure_otel(app)

    @app.before_request
    def _start_timer():
        g.request_start_time = time.perf_counter()

    @app.after_request
    def _record_metrics_and_log(response):
        endpoint = request.url_rule.rule if request.url_rule else "unmatched"
        duration = time.perf_counter() - getattr(g, "request_start_time", time.perf_counter())
        if endpoint not in ("/metrics", "/healthz", "/readyz"):
            REQUEST_COUNT.labels(request.method, endpoint, str(response.status_code)).inc()
            REQUEST_LATENCY.labels(request.method, endpoint).observe(duration)
            logger.info(
                "http_request",
                extra={
                    "method": request.method,
                    "path": request.path,
                    "status": response.status_code,
                    "duration_ms": round(duration * 1000, 2),
                },
            )
        return response

    @app.route("/healthz", methods=["GET"])
    def healthz():
        return jsonify({"status": "ok"}), 200

    @app.route("/readyz", methods=["GET"])
    def readyz():
        try:
            db.session.execute(text("SELECT 1"))
            return jsonify({"status": "ready"}), 200
        except Exception:
            return jsonify({"status": "not_ready"}), 503

    @app.route("/metrics", methods=["GET"])
    def metrics():
        return generate_latest(), 200, {"Content-Type": CONTENT_TYPE_LATEST}

    return app
