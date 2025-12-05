#!/bin/bash
/usr/bin/mysql -u etle --database etle -petlepassword < /tmp/init.sql
/usr/bin/mysql -u etle --database etle -petlepassword < /tmp/region.sql
/usr/bin/mysql -u etle --database etle -petlepassword < /tmp/villages1.sql
/usr/bin/mysql -u etle --database etle -petlepassword < /tmp/villages2.sql
/usr/bin/mysql -u etle --database etle -petlepassword < /tmp/villages3.sql
