# telehost

Petit serveur Go qui utilise Telegram comme stockage de fichiers et expose
chaque fichier via un lien public stable (`http://ton-domaine/f/{file_id}/{nom}`).

Le fichier est envoyé au bot via `sendDocument`, puis servi en le
re-téléchargeant côté serveur (`getFile` + proxy) à chaque requête : le token
du bot n'est jamais exposé dans l'URL publique.

**Aucune écriture disque** : le `file_id` renvoyé par Telegram (déjà un
identifiant unique et non devinable) sert directement de clé dans l'URL
publique. Le serveur est totalement sans état — pas de base de données, pas
de fichier de mapping à sauvegarder ou sauvegarder.

## Configuration

1. Crée un bot via [@BotFather](https://t.me/BotFather) → récupère le token
   (`TELEGRAM_BOT_TOKEN`).
2. Choisis où les fichiers seront stockés :
   - le plus simple : envoie un message au bot depuis ton propre compte,
     puis récupère ton `chat_id` (ex. via `https://api.telegram.org/bot<TOKEN>/getUpdates`) ;
   - ou crée un canal privé, ajoute le bot comme admin, et utilise l'ID du
     canal (négatif, du type `-100xxxxxxxxxx`).
3. Configure les variables, soit via un fichier `.env` (pratique en dev),
   soit via de vraies variables d'environnement (recommandé en prod) :

```bash
cp .env.example .env
# édite .env avec ton token et ton chat_id
go run .
```

`.env` est chargé automatiquement au démarrage (via
[joho/godotenv](https://github.com/joho/godotenv)) et n'écrase jamais une
variable déjà présente dans l'environnement — en prod, tu peux donc
continuer à passer la config via de vraies env vars sans te soucier d'un
éventuel `.env` qui traînerait.

Variables d'environnement disponibles :

| Variable | Défaut | Description |
|---|---|---|
| `TELEGRAM_BOT_TOKEN` | — (requis) | Token du bot Telegram |
| `TELEGRAM_CHAT_ID` | — (requis) | Chat/canal où les fichiers sont stockés |
| `PORT` | `8080` | Port d'écoute HTTP |
| `PUBLIC_BASE_URL` | `http://localhost:$PORT` | Base des liens publics générés |
| `MAX_UPLOAD_MB` | `20` | Taille max d'upload (voir limite ci-dessous) |

## Utilisation

- Ouvre `http://localhost:8080/` pour uploader un fichier via le formulaire web.
- Ou en ligne de commande :

```bash
curl -F "file=@mon-fichier.pdf" http://localhost:8080/upload
# {"file_id":"BQACAgQAAxk...", "url":"http://localhost:8080/f/BQACAgQAAxk.../mon-fichier.pdf"}
```
