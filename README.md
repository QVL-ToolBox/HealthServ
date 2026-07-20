# Health

Health est l'API de supervision de la flotte ToolBox. Service **lecture seule** écrit en **Go** (100 % bibliothèque standard, aucune dépendance externe), il remplace l'ancien daemon Rust `HealthServ` (redémarrages programmés, purge RAM, relance de services) dont le périmètre est abandonné.

Health n'agit jamais sur les machines ni sur les services : il se contente d'observer et d'exposer leur état.

## États d'un service

Chaque service supervisé est décrit par un état parmi trois :

- **up** — le service répond et est opérationnel.
- **idle** — le service est volontairement à l'arrêt mais peut être réveillé à la demande (scale-to-zero). Ce n'est ni une panne ni une indisponibilité.
- **down** — le service devrait répondre mais ne répond pas : il est considéré en panne.

## Modes de supervision

- **HTTP-only** (mode actuel) — Health interroge périodiquement l'endpoint de santé de chaque service via HTTP GET. Seuls les états **up** et **down** sont distinguables : une réponse `2xx` vaut **up** ; une réponse non-`2xx`, un timeout ou une cible injoignable vaut **down**. En HTTP-only, l'état **idle** n'est jamais produit.
- **k8s** (à venir, backlog) — en environnement Kubernetes, Health détecte automatiquement qu'il tourne in-cluster et lit l'état des workloads. Le scale-to-zero devient observable, ce qui permet de distinguer **idle** de **down**.

## État global

Le champ `global` agrège l'état des services non-**idle** :

- **up** — tous les services non-idle sont **up**.
- **down** — tous les services non-idle sont **down**.
- **degraded** — sinon (mélange up/down).

Les services **idle** sont neutres : ils n'influencent pas `global`. Par convention de vacuité, une liste vide ou entièrement **idle** donne `global` = **up**.

## Endpoints

### `GET /health` (disponible)

Liveness du service Health lui-même.

- `200 OK`
- `Content-Type: application/json`
- Corps : `{"status":"ok"}`

### `GET /status` (disponible)

État agrégé de la flotte supervisée, lu depuis le dernier snapshot en mémoire. Cet endpoint ne déclenche aucun poll : il renvoie l'instantané produit par la boucle de fond.

- `200 OK` dès qu'un snapshot existe, même si des services sont **down**.
- `503 Service Unavailable` tant qu'aucun snapshot n'a encore été produit (fenêtre très courte : un premier snapshot est produit dès le démarrage).
- `generated_at` porte l'horodatage RFC3339 (UTC) du dernier snapshot.

```json
{
  "generated_at": "2026-07-20T10:00:00Z",
  "global": "degraded",
  "services": [
    { "name": "aigate", "state": "up" },
    { "name": "missive", "state": "up" },
    { "name": "logbook", "state": "down" }
  ]
}
```

## Services supervisés

La liste des services à sonder est décrite dans `services.json` à la racine du dépôt.

```json
{
  "services": [
    { "name": "aigate", "url_health": "http://127.0.0.1:8080/health" }
  ]
}
```

Par service : `name` et `url_health` sont obligatoires ; `namespace` et `deployment` sont optionnels (tolérés au parsing, réservés au futur mode k8s, inutilisés en HTTP-only).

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

| Variable                | Défaut | Description                                                        |
| ----------------------- | ------ | ------------------------------------------------------------------ |
| `HEALTH_PORT`           | `8130` | Port d'écoute du serveur HTTP.                                     |
| `HEALTH_POLL_INTERVAL`  | `10`   | Intervalle entre deux cycles de poll, en secondes.                 |

Le port `8130` est choisi pour ne pas entrer en collision avec les services supervisés (`8080` aigate, `8184` missive, `8185` logbook).

Chaque cycle sonde tous les services en parallèle avec un timeout HTTP borné à 3 s par cible, afin qu'une cible qui pend ne retarde pas les autres ni ne gèle le cycle.
