# =============================================================================
# AEEF Production Tier - FastAPI Production Image
# Multi-stage build for minimal attack surface and optimized image size
# =============================================================================

FROM python:3.12-slim AS builder

WORKDIR /app

# Install uv for fast, reproducible dependency resolution
RUN pip install uv

# Copy dependency manifests first for layer caching
COPY pyproject.toml uv.lock ./

# Install production dependencies only (no dev deps)
RUN uv sync --frozen --no-dev

# -----------------------------------------------------------------------------
# Production runtime stage
# -----------------------------------------------------------------------------
FROM python:3.12-slim AS runner

WORKDIR /app

# Create non-root system user for security
RUN groupadd --system aeef && useradd --system --gid aeef app

# Copy virtualenv from builder stage
COPY --from=builder /app/.venv /app/.venv

# Copy application source
COPY src/ ./src/

# Drop privileges
USER app

# Ensure virtualenv binaries are on PATH
ENV PATH="/app/.venv/bin:$PATH"

EXPOSE 8000

# Run with multiple workers for production throughput
CMD ["uvicorn", "src.api.main:app", "--host", "0.0.0.0", "--port", "8000", "--workers", "4"]
