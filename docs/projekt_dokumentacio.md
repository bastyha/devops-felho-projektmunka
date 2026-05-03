# Stack

## Adatbázis

Az adatbázisnak postgres-t használok. Production szinten megbízható. Nyílt forráskódú, ingyenes
és lokálisan futtatható, így tudom az adatok hova kerülnek. A dokumentációja kiemelkedő,
így sokat nem kell gondolkodni az egyes funkciók működésén. Könnyen konténerizálható.


## Backend

A backendet a Go programozási nyelvben írom. Keretrendszert nem használok, viszont a `http` 
package és nyelv alapvető sajátossagai miatt egészen egyszerű hatékonyan dologzni vele. 
A `http` package a lekéréseket alapból több szálon futtatja, amivel fájdalom nélkül
lehet gyors szervereket írni. A nyelv rengeteg dokumentációval rendelkezik, és 
beéptített csomagkezelővel, így ha tudás vagy funckió hiányzik az gyorsan pótolható.


## Frontend

A frontend-et a React keretrendszerben írom. A keretrendszerrel sok tapasztalatom van. 
A keretrendszer egyik előnye hogy kis pojekteket gyorsan lehet benne fejleszteni. 
A fejlesztést lehet TypeScript és JavaScript nyelven is végezni, és én JavaScript-ben 
fogom. Azért nem a TypeScript-et választottam, mivel a fejelsztést jelentős mennyiségű 
"boilerplate" megírásával nehezíti, és egy egyszemélyes projekt esetében erre nincs 
szükségem.

# Követelmények

## Funkcionális

- Felhasználó és admin kezelés
    - Authentikáció
    - Regisztráció
- CRUD műveletek
    - Egyszereplős poszt lánc (pl.: kertészeti napló)
        - minden CRUD művelet + további posztokkal bővítés
    - Többszereplős poszt lánc (fórum)
        - minden CRUD művelet + további posztokkal bővítés
    - Posztok 
    - Kihívások
        - minden CRUD művelet + publikus naplók beküldése

## Nem-funkcionális

- Nem admin felhasználók hozzáférésének korlátozás (authorizáció)
    - Kihívások kezelése csak admin által
- Egyszereplős poszt lánc: Kertészeti projekt/napló
    - publikus/privát
    - posztok hozzácsatolása
- Poszthoz lehessen képet és szöveget csatolni
- Többszereplős poszt lánc: Fórum
    - Növény azonosítás
    - kertevő kezelés
    - kerttervezés
    - növény kezelés
    - meg lehessen oldani a fórumot
    - interaktívan lehessen kommunikálni
- Közösségi kihívások 
    - lehessen pontozni a beadott naplókat
    - vissza lehessen vonni napló beadást

