SERVICE LEVEL AGREEMENT : Maxi-Knows

This Service Level Agreement covers our groups project - Maxi-Knows - Scope, Service levels, Maintenance Policies, Incident Response, Backups, and Breaches/Postmortems

Written on 12-10-2026 and valid through the exam period


1. Scope - Covers https://maxi-knows.dk
Included API's : 

Method	Path				Purpose
GET		/api/search			Search indexed pages
POST	/api/register		Create a user account
POST	/api/login			Log in
POST	/api/logout			Log out
GET		/api/weather		Get weather information
GET		/api/location		Get location information


Excluded API's

Webcrawlers
Grafana dashboard (Internal JSON)



2.  Performance metrics

Uptime: 95% per month | HTTP Check every 60 minutes. We acknowledge that this could miss downtimes within every hour, but we are limited to a certain amount, 
95% of search requests complete in under 500 ms, measured server-side.


3. Maintenance 

Planned downtime announced 24 hours beforeand

4. Security Measures

All traffic uses HTTPS (Let's Encrypt certificate). HTTP is redirected to HTTPS.

Passwords are hashed with bcrypt. Old MD5 hashes from the legacy app are upgraded to bcrypt.

SSH accepts key logins only (no passwords), and fail2ban bans IPs that keep failing to log in

5. Incident response 

Incidents are reported through our monitoring policies, and via Github Issues.

Critical Incidents example : Site is down | Response time : Within 1 week (Outside public holidays)

Minor Incident Example : Broken features : Reponse time within 1 week

6. Backups 
Database backed up every 24 hours, kept for 1 week.

Database backups are kept on Google Drives and an individual PC drive within the group. Restoration is tested. 

6. Breaches
Documented via postmortems

7. Compliance
In compliance wit GDPR, only username, email and password (hash) is stores within our application database. 
