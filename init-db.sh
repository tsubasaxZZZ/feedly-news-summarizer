#!/bin/sh

# Import db from dump sql
for i in {1..50}; do mysql -u root -p${MYSQL_ROOT_PASSWORD} -h db -e "show databases" && s=0 && break || s=$? && sleep 2; done
if [ ! $s -eq 0 ]; then exit $s; fi
mysql -u root -h db -p${MYSQL_ROOT_PASSWORD} -e "create database feedly;"
mysql -u root -h db -p${MYSQL_ROOT_PASSWORD} -D feedly < db.sql
touch done
sleep infinity
