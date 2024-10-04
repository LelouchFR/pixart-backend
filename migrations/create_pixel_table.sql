CREATE TABLE IF NOT EXISTS `pixart`.`pixel` (
    x INT NOT NULL,
    y INT NOT NULL,
    color INT,
    user_id INT,
    created_at VARCHAR(100),
    PRIMARY KEY(x, y)
);
