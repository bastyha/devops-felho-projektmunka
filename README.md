# Docker-es futtatás

Az egész alkalmazás konténerizálva van, így amennyiben van a gépen docker,
akkor elég a root mappában a `docker compose up` kiadása, és akkor elindul
a szerver minden komponense, és használható is az alkalmazás. Az inicializált
adatbázist `./db-data` alá hozza létre. A frontend az `5050`-es porton indul,
a backend pedig a `8080`-ason.

# Natív futtatás

## Adatbázis

Az adatbázis futtatásához postgres-re van szükség, azon belül egy `szent` felhasználóra `1234` jelszóval, és egy `gardener` adatbázisra, amit az `init.sql` segítségével lehet inicializálni.

## Backend

Szükség van a [Go nyelvre](https://go.dev/dl/) majd a backend mappában szintén le kell tölteni a dependecy-ket a `go mod download` paranccsal. Ezek után a `go run .` paranccsal elindul a szerver.

## Frontend

Node-ra van szükség. A frontend mappában le kell tölteni a dependency-ket `npm install`-al, majd `npm run dev` kiadása után elindul a szerver.

[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/ApGWrhYx)
