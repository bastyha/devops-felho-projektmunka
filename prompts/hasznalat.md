# AI-használat és szakmai ellenőrzés

## Felhasználás

AI-asszisztens segített a DevOps-hiányok felmérésében, a CI/CD és megfigyelési
konfiguráció kialakításában, a dokumentáció megírásában, valamint egy Go API
felhasználói folyamat tesztjének előkészítésében. Nem adott át hozzáférési
titkot vagy külső szolgáltatásnak forráskódot; minden változtatás a
repositoryban, emberi ellenőrzés mellett készült.

## Ellenőrzési módszer

- A Compose, Kubernetes, GitHub Actions és Prometheus fájlok belső
  hivatkozásait és konfigurációját ellenőrizni kell a beadás előtt.
- A backend teszt a tényleges regisztráció, hibás majd sikeres belépés, napló
  létrehozása és adatbázisba írt bejegyzés útvonalát futtatja.
- A frontend lint és production build, a Go race-detector/vet, függőségi audit,
  titok- és konténervizsgálat a CI része.
- A backup-visszaállítás külön PostgreSQL konténeren történik, nem az éles
  vagy fejlesztői adatok felülírásával.

Az AI által javasolt parancs, konfiguráció vagy technikai állítás nem
tekinthető bizonyítéknak önmagában. A végleges bizonyíték a sikeresen lefutó
CI, a teszteredmény, a restore drill és az üzemeltetői ellenőrzés.
