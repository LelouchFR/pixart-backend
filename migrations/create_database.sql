CREATE USER IF NOT EXISTS 'root'@'%' IDENTIFIED BY 'root';
GRANT ALL PRIVILEGES ON *.* TO 'root'@'%' WITH GRANT OPTION;
FLUSH PRIVILEGES;

CREATE DATABASE IF NOT EXISTS pixart;

USE pixart;

CREATE TABLE IF NOT EXISTS `pixart`.`pixel` (
    x INT NOT NULL,
    y INT NOT NULL,
    color INT,
    user_id INT,
    edit_count INT,
    created_at VARCHAR(100),
    PRIMARY KEY(x, y)
);

CREATE TABLE IF NOT EXISTS `pixart`.`user` (
    id INT AUTO_INCREMENT,
    username VARCHAR(100) UNIQUE,
    password VARCHAR(100),
    department INT,
    tiles_placed INT,
    PRIMARY KEY(id)
);
