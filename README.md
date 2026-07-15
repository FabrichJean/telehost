# telehost

Petit serveur Go qui utilise Telegram comme stockage de fichiers et expose
chaque fichier via un lien public stable (`http://ton-domaine/f/{file_id}/{nom}`).

Le fichier est envoyé au bot via `sendDocument`, puis servi en le
re-téléchargeant côté serveur (`getFile` + proxy) à chaque requête : le token
du bot n'est jamais exposé dans l'URL publique.
