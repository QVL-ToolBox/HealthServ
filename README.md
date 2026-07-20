# Health

Health est l'API de supervision de la flotte ToolBox. Service **lecture seule** écrit en **Go** (100 % bibliothèque standard, aucune dépendance externe), il remplace l'ancien daemon Rust `HealthServ` (redémarrages programmés, purge RAM, relance de services) dont le périmètre est abandonné.

Health n'agit jamais sur les machines ni sur les services : il se contente d'observer et d'exposer leur état.

## États d'un service

Chaque service supervisé est décrit par un état parmi trois :

- **up** — le service répond et est opérationnel.
- **idle** — le service est volontairement à l'arrêt mais peut être réveillé à la demande (scale-to-zero). Ce n'est ni une panne ni une indisponibilité.
- **down** — le service devrait répondre mais ne répond pas : il est considéré en panne.

## Modes de supervision

- **HTTP-only** (mode actuel) — Health interroge les endpoints de santé des services via HTTP. Seuls les états **up** et **down** sont distinguables : un service qui ne répond pas est **down**.
- **k8s** (à venir, backlog) — en environnement Kubernetes, Health détecte automatiquement qu'il tourne in-cluster et lit l'état des workloads. Le scale-to-zero devient observable, ce qui permet de distinguer **idle** de **down**.

## Endpoints

### `GET /health` (disponible)

Liveness du service Health lui-même.

- `200 OK`
- `Content-Type: application/json`
- Corps : `{"status":"ok"}`

### `GET /status` (à venir — US2)

État agrégé de la flotte supervisée. Format cible :

```json
{
  "generated_at": "2026-07-20T10:00:00Z",
  "global": "up",
  "services": [
    { "name": "api-gateway", "state": "up" },
    { "name": "auth-api", "state": "down" }
  ]
}
```

## Build

```sh
go build -o health .
```

Produit le binaire `health` (`health.exe` sous Windows).

## Lancement

```sh
./health
```

Health démarre le serveur HTTP puis s'arrête proprement sur `SIGINT` (Ctrl+C) ou `SIGTERM`, en laissant aux requêtes en cours un délai borné pour se terminer.

## Configuration

| Variable      | Défaut | Description                        |
| ------------- | ------ | ---------------------------------- |
| `HEALTH_PORT` | `8130` | Port d'écoute du serveur HTTP.     |

Le port `8130` est choisi pour ne pas entrer en collision avec les services de la flotte (`8080` api-gateway, `8081` auth-api, `3000`/`3001` portails, `61000` ui-library).
