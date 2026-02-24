from fastapi import APIRouter, Response, status

router = APIRouter()


async def _ping_database() -> bool:
    return True


async def _ping_redis() -> bool:
    return True


async def _check_aeef_governance() -> bool:
    return True


@router.get('/health')
async def health() -> Response | dict:
    checks = {
        'database': 'ok' if await _ping_database() else 'degraded',
        'redis': 'ok' if await _ping_redis() else 'degraded',
        'aeef': 'ok' if await _check_aeef_governance() else 'degraded',
    }
    body = {'status': 'ok' if all(v == 'ok' for v in checks.values()) else 'degraded', 'checks': checks}
    code = status.HTTP_200_OK if body['status'] == 'ok' else status.HTTP_503_SERVICE_UNAVAILABLE
    return Response(content=__import__('json').dumps(body), media_type='application/json', status_code=code)
