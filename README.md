# steamlog

A small utility to send a webhook when a certain device plays a steam game. When a steam game gets booted a sample payload like the one shown below gets sent to an endpoint of your choosing:

```json
{
  "os": "linux",
  "device": "steam-deck",
  "game": {
    "name": "Hades II",
    "app_id": 1145350
  }
}
```
