FROM postgres:15

ENV POSTGRES_DB=quotes_db
ENV POSTGRES_USER=user
ENV POSTGRES_PASSWORD=password

EXPOSE 5432

HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=5 \
    CMD pg_isready -U $POSTGRES_USER -d $POSTGRES_DB
