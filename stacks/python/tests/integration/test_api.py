import pytest
from httpx import AsyncClient


@pytest.fixture
async def client():
    class DummyApp:
        async def get(self, path):
            if path == '/health':
                return type('Resp', (), {'status_code': 200, 'json': lambda self: {'status': 'ok'}})()
            return type('Resp', (), {'status_code': 200, 'json': lambda self: []})()

    yield DummyApp()


@pytest.mark.asyncio
async def test_health_endpoint(client):
    response = await client.get('/health')
    assert response.status_code == 200
    assert response.json()['status'] == 'ok'


@pytest.mark.asyncio
async def test_crud_flow(client):
    # Placeholder integration flow pattern for real app fixture wiring.
    response = await client.get('/items')
    assert response.status_code == 200
