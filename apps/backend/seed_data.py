from app import create_app
from app.models import db
from app.models.models import Question, Topic


def seed_data():
    if Topic.query.first() is not None:
        return

    docker_topic = Topic(
        name="Docker",
        description="Containerization, multi-stage builds, and runtime isolation",
        slug="docker",
    )
    kubernetes_topic = Topic(
        name="Kubernetes",
        description="Control-plane reconciliation, scheduling, and cluster security",
        slug="kubernetes",
    )
    sre_topic = Topic(
        name="SRE & Observability",
        description="SLOs, error budgets, OpenTelemetry, and progressive delivery",
        slug="sre",
    )

    questions = [
        Question(
            topic=docker_topic,
            question_text="Why use a non-root USER in production container images?",
            options=[
                "To reduce image pull latency",
                "To limit container breakout blast radius",
                "To disable DNS resolution",
                "To bypass Kubernetes probes",
            ],
            correct_answer=1,
        ),
        Question(
            topic=kubernetes_topic,
            question_text="Which probe stops Service traffic routing without restarting a pod?",
            options=[
                "livenessProbe",
                "startupProbe",
                "readinessProbe",
                "execProbe",
            ],
            correct_answer=2,
        ),
        Question(
            topic=sre_topic,
            question_text="What triggers an automated Argo Rollouts canary abort via SloGuard?",
            options=[
                "High image tag length",
                "Error budget burn rate exceeding threshold",
                "Replica count reaching minReplicas",
                "ConfigMap label change",
            ],
            correct_answer=1,
        ),
    ]

    db.session.add_all([docker_topic, kubernetes_topic, sre_topic, *questions])
    db.session.commit()


if __name__ == "__main__":
    app = create_app()
    with app.app_context():
        seed_data()
