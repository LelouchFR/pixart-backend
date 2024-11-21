CREATE TABLE IF NOT EXISTS `pixart_test`.`user` (
    id INT AUTO_INCREMENT,
    username VARCHAR(100) UNIQUE,
    password VARCHAR(100),
    department INT,
    tiles_placed INT,
    PRIMARY KEY(id)
);
