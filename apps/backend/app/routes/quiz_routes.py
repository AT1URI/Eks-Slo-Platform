import random
from flask import jsonify, request
from app.auth import require_admin_token
from app.models import db
from app.models.models import Question, Topic
from . import quiz_bp

MAX_QUIZ_QUESTIONS = 15


@quiz_bp.route("/<topic_slug>", methods=["GET"])
def get_quiz(topic_slug):
    topic = Topic.query.filter_by(slug=topic_slug).first()
    if topic is None:
        return jsonify({"error": "Topic not found"}), 404

    all_questions = Question.query.filter_by(topic_id=topic.id).all()
    if not all_questions:
        return (
            jsonify(
                {
                    "title": topic.name,
                    "questions": [],
                    "total_questions": 0,
                    "selected_questions": 0,
                }
            ),
            200,
        )

    selected_questions = random.sample(
        all_questions, min(MAX_QUIZ_QUESTIONS, len(all_questions))
    )
    return (
        jsonify(
            {
                "title": topic.name,
                "questions": [q.to_dict(shuffle=True) for q in selected_questions],
                "total_questions": len(all_questions),
                "selected_questions": len(selected_questions),
            }
        ),
        200,
    )


@quiz_bp.route("/submit", methods=["POST"])
def submit_quiz():
    data = request.get_json(silent=True) or {}
    topic_slug = data.get("topic")
    answers = data.get("answers")

    if not isinstance(topic_slug, str) or not isinstance(answers, dict) or not answers:
        return jsonify({"error": "Invalid submission payload"}), 400

    topic = Topic.query.filter_by(slug=topic_slug).first()
    if topic is None:
        return jsonify({"error": "Topic not found"}), 404

    try:
        question_ids = [int(qid) for qid in answers.keys()]
    except (TypeError, ValueError):
        return jsonify({"error": "Question IDs must be integers"}), 400

    questions = Question.query.filter(
        Question.topic_id == topic.id, Question.id.in_(question_ids)
    ).all()

    correct_count = 0
    total_questions = len(questions)
    for question in questions:
        if answers.get(str(question.id)) == question.correct_answer:
            correct_count += 1

    score = (correct_count / total_questions * 100) if total_questions > 0 else 0.0
    return (
        jsonify({"score": score, "correct": correct_count, "total": total_questions}),
        200,
    )


@quiz_bp.route("/questions", methods=["GET"])
def list_questions():
    questions = Question.query.order_by(Question.id.asc()).all()
    return jsonify([q.to_dict(shuffle=False) for q in questions]), 200


@quiz_bp.route("/questions", methods=["POST"])
@require_admin_token
def create_question():
    data = request.get_json(silent=True) or {}
    required = ("topic_slug", "question_text", "options", "correct_answer")
    if not all(k in data for k in required):
        return jsonify({"error": "Missing required fields"}), 400

    options = data.get("options")
    correct_idx = data.get("correct_answer")
    if not isinstance(options, list) or len(options) < 2:
        return jsonify({"error": "options must be a list of at least 2 choices"}), 400
    if not isinstance(correct_idx, int) or isinstance(correct_idx, bool) or not (0 <= correct_idx < len(options)):
        return jsonify({"error": "correct_answer must be a valid option index"}), 400

    topic = Topic.query.filter_by(slug=data["topic_slug"]).first()
    if topic is None:
        return jsonify({"error": "Topic not found"}), 404

    question = Question(
        topic_id=topic.id,
        question_text=str(data["question_text"]).strip(),
        options=options,
        correct_answer=correct_idx,
    )
    db.session.add(question)
    db.session.commit()
    return jsonify(question.to_dict(shuffle=False)), 201


@quiz_bp.route("/questions/<int:question_id>", methods=["DELETE"])
@require_admin_token
def delete_question(question_id):
    question = db.session.get(Question, question_id)
    if question is None:
        return jsonify({"error": "Question not found"}), 404

    db.session.delete(question)
    db.session.commit()
    return "", 204
