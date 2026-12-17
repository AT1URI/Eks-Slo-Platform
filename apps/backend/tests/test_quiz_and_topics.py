def test_get_topics_returns_seeded_topics(client):
    resp = client.get("/api/topics")
    assert resp.status_code == 200
    slugs = {t["id"] for t in resp.get_json()}
    assert {"docker", "kubernetes", "sre"}.issubset(slugs)


def test_create_topic_requires_admin_bearer_token(client):
    payload = {"name": "Terraform", "description": "IaC", "slug": "terraform"}
    unauth = client.post("/api/topics", json=payload)
    assert unauth.status_code == 401

    wrong = client.post(
        "/api/topics",
        json=payload,
        headers={"Authorization": "Bearer wrong-token"},
    )
    assert wrong.status_code == 403


def test_create_topic_and_duplicate_conflict(client, admin_headers):
    payload = {"name": "Terraform", "description": "IaC", "slug": "terraform"}
    created = client.post("/api/topics", json=payload, headers=admin_headers)
    assert created.status_code == 201
    assert created.get_json()["id"] == "terraform"

    dup = client.post("/api/topics", json=payload, headers=admin_headers)
    assert dup.status_code == 409


def test_quiz_fetch_and_submit_scoring(client):
    quiz_resp = client.get("/api/quiz/docker")
    assert quiz_resp.status_code == 200
    data = quiz_resp.get_json()
    assert data["selected_questions"] >= 1

    # Fetch unshuffled ground truth to verify scoring determinism
    questions = client.get("/api/quiz/questions").get_json()
    target_q = next(q for q in questions if "non-root USER" in q["question"])

    submit_resp = client.post(
        "/api/quiz/submit",
        json={
            "topic": "docker",
            "answers": {str(target_q["id"]): target_q["correct_answer"]},
        },
    )
    assert submit_resp.status_code == 200
    assert submit_resp.get_json()["score"] == 100.0


def test_submit_rejects_non_integer_question_ids(client):
    resp = client.post(
        "/api/quiz/submit",
        json={"topic": "docker", "answers": {"bad-id": 0}},
    )
    assert resp.status_code == 400


def test_create_question_validates_bounds(client, admin_headers):
    resp = client.post(
        "/api/quiz/questions",
        json={
            "topic_slug": "docker",
            "question_text": "Invalid answer index?",
            "options": ["A", "B"],
            "correct_answer": 5,
        },
        headers=admin_headers,
    )
    assert resp.status_code == 400
