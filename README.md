# qrpay-cz-service

HTTP mikroslužba pro generování QR platebních kódů (česká QR Platba / SPAYD) napsaná v Go.

## Funkce

- Generuje QR kód **lokálně** (bez závislosti na externím API)
- Vrací PNG obrázek přímo v odpovědi
- Docker scratch image ~8 MB, žádné runtime závislosti

## Parametry

| Parametr | Povinný | Popis | Příklad |
|----------|---------|-------|---------|
| `account` | ✓ | Číslo účtu ve formátu `číslo/kódBanky` nebo `předčíslí-číslo/kódBanky` | `1027608117/6100` |
| `amount` | — | Částka (desetinná tečka nebo čárka) | `123.50` |
| `currency` | — | Kód měny (ISO 4217) | `CZK` |
| `vs` | — | Variabilní symbol | `456` |
| `ks` | — | Konstantní symbol | `0308` |
| `ss` | — | Specifický symbol | `12345` |
| `message` | — | Zpráva pro příjemce (max 60 znaků) | `Faktura+123` |

## Spuštění

### Lokálně

```bash
go run main.go
```

### Docker

```bash
docker build -t qrpay-cz-service .
docker run -p 8080:8080 qrpay-cz-service
```

Port lze změnit proměnnou prostředí `PORT`:

```bash
docker run -e PORT=9000 -p 9000:9000 qrpay-cz-service
```

## Příklad požadavku

```
http://localhost:8080/?account=1027608117/6100&amount=123&currency=CZK&vs=456&message=Josef+%C4%8Cenda
```

Odpověď: `Content-Type: image/png` s QR kódem ve formátu SPAYD (QR Platba).

## Závislosti

- [`github.com/dundee/qrpay`](https://pkg.go.dev/github.com/dundee/qrpay) — SPAYD string + PNG generování
- [`github.com/skip2/go-qrcode`](https://pkg.go.dev/github.com/skip2/go-qrcode) — QR kód enkódování (transitní závislost)
- [`github.com/jbub/banking`](https://pkg.go.dev/github.com/jbub/banking) — IBAN validace (transitní závislost)
