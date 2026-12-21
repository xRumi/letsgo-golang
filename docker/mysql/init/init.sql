CREATE DATABASE IF NOT EXISTS mydb;
CREATE DATABASE IF NOT EXISTS mydb_test;

CREATE USER 'web'@'%' IDENTIFIED BY 'pa$$word';
CREATE USER 'web_test'@'%' IDENTIFIED BY 'pa$$word';

GRANT ALL PRIVILEGES ON mydb.* TO 'web'@'%';
GRANT ALL PRIVILEGES ON mydb_test.* TO 'web_test'@'%';