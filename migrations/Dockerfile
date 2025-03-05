FROM mysql/mysql-server:latest
# Add dump, so it's running back up
COPY create_database.sql /docker-entrypoint-initdb.d/
EXPOSE 3306
