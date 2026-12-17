from flask import jsonify, request
from sqlalchemy.exc import IntegrityError
from app.auth import require_admin_token
from app.models import db
from app.models.models import Topic
from . import topic_bp


@topic_bp.route("", methods=["GET"])
def get_topics():
    topics = Topic.query.order_by(Topic.id.asc()).all()
    return jsonify([topic.to_dict() for topic in topics]), 200


@topic_bp.route("", methods=["POST"])
@require_admin_token
def create_topic():
    data = request.get_json(silent=True) or {}
    if not all(isinstance(data.get(k), str) and data[k].strip() for k in ("name", "description", "slug")):
        return jsonify({"error": "Missing or invalid required fields"}), 400

    topic = Topic(
        name=data["name"].strip(),
        description=data["description"].strip(),
        slug=data["slug"].strip(),
    )
    try:
        db.session.add(topic)
        db.session.commit()
        return jsonify(topic.to_dict()), 201
    except IntegrityError:
        db.session.rollback()
        return jsonify({"error": "Topic name or slug already exists"}), 409


@topic_bp.route("/<int:topic_id>", methods=["PUT"])
@require_admin_token
def update_topic(topic_id):
    topic = db.session.get(Topic, topic_id)
    if topic is None:
        return jsonify({"error": "Topic not found"}), 404

    data = request.get_json(silent=True) or {}
    if "name" in data:
        topic.name = str(data["name"]).strip()
    if "description" in data:
        topic.description = str(data["description"]).strip()
    if "slug" in data:
        topic.slug = str(data["slug"]).strip()

    try:
        db.session.commit()
        return jsonify(topic.to_dict()), 200
    except IntegrityError:
        db.session.rollback()
        return jsonify({"error": "Topic name or slug conflict"}), 409


@topic_bp.route("/<int:topic_id>", methods=["DELETE"])
@require_admin_token
def delete_topic(topic_id):
    topic = db.session.get(Topic, topic_id)
    if topic is None:
        return jsonify({"error": "Topic not found"}), 404

    db.session.delete(topic)
    db.session.commit()
    return "", 204
