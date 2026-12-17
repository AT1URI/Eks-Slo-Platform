import pytest
from app import create_app
from app.config import TestConfig
from app.models import db
from seed_data import seed_data


@pytest.fixture()
def app():
    application = create_app(TestConfig)
    with application.app_context():
        db.create_all()
        seed_data()
        yield application
        db.session.remove()
        db.drop_all()


@pytest.fixture()
def client(app):
    return app.test_client()


@pytest.fixture()
def admin_headers():
    return {"Authorization": "Bearer test-admin-token"}
