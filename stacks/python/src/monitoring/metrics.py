from prometheus_fastapi_instrumentator import Instrumentator
from prometheus_client import Counter, Histogram

ai_contribution_counter = Counter(
    "aeef_ai_contributions_total",
    "Total AI-assisted code contributions",
    ["tool", "agent_role"],
)

quality_gate_duration = Histogram(
    "aeef_quality_gate_seconds",
    "Time spent in quality gate checks",
    ["gate_name"],
)


def setup_metrics(app) -> Instrumentator:
    instrumentator = Instrumentator()
    instrumentator.instrument(app).expose(app, endpoint="/metrics")
    return instrumentator
