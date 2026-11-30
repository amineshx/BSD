# CryptoBox

CryptoBox est une API Go de chiffrements classiques. Elle contient les modules César, substitution, transposition et Vigenère, avec des endpoints de chiffrement/déchiffrement et des endpoints solveur.

## Lancer le serveur

Depuis le dossier `backend` :

```sh
go run ./cmd/cryptobox
```

Le serveur écoute sur `http://localhost:8080`. La variable `PORT` permet de choisir un autre port. La documentation interactive est disponible sur `/docs/` et le contrat OpenAPI sur `/openapi.yaml`.

Lancer les tests :

```sh
go test ./...
```

## Vigenère — conventions

Les opérations Vigenère mettent le texte en majuscules et retirent les accents français (par exemple `Clé à l'école` devient `CLE A L'ECOLE`). Les espaces, chiffres et signes de ponctuation sont conservés sans consommer de lettre de clé. La clé est normalisée de la même façon et seuls ses caractères A–Z sont utilisés.

Pour une lettre de texte de rang `P` et une lettre de clé de rang `K` (A = 0, …, Z = 25) :

- chiffrement : `C = (P + K) mod 26` ;
- déchiffrement : `P = (C - K + 26) mod 26`.

Les fonctions publiques sont `cipher.EncryptVigenere(message, key)` et `cipher.DecryptVigenere(message, key)`. Elles traitent uniquement les lettres comme des caractères chiffrables ; la position de clé est avancée après chaque lettre A–Z.

## Casseur Vigenère à longueur connue

`cipher.BreakVigenere(ciphertext, keyLength)` applique l'algorithme demandé dans le TP : il retire les caractères qui ne sont pas des lettres, répartit les lettres dans `keyLength` colonnes, repère la lettre la plus fréquente de chaque colonne et suppose qu'elle chiffre E. Le décalage entre cette lettre et E donne la lettre de clé. La clé obtenue peut ensuite être passée à `cipher.DecryptVigenere`.

Cette méthode correspond au barème du TP et fonctionne mieux sur un texte français suffisamment long. Comme toute estimation fondée uniquement sur la fréquence maximale, elle peut être imprécise pour des textes courts ou atypiques ; vérifier la lisibilité du texte déchiffré est nécessaire.

## API Vigenère

Toutes les routes utilisent `POST` avec un corps JSON.

| Route | Corps de requête | Réponse |
| --- | --- | --- |
| `/api/vigenere/encrypt` | `{"message":"ATTAQUE A L'AUBE","key":"CLE"}` | `{"result":"CEXCBYG L P'CFFG"}` |
| `/api/vigenere/decrypt` | `{"message":"CEXCBYG L P'CFFG","key":"CLE"}` | `{"result":"ATTAQUE A L'AUBE"}` |
| `/api/vigenere/break` | `{"message":"<texte chiffré>","keyLength":8}` | Clé estimée et texte déchiffré |
| `/api/vigenere/break/upload` | `multipart/form-data`: `file` + `keyLength` | Clé estimée et texte déchiffré |
| `/api/vigenere/solve/upload` | `multipart/form-data`: `file` | Candidats clé + texte déchiffré pour L = 2 à 10 |
| `/api/vigenere/solve` | `{"message":"UPLIQTHW","key":"VGYAZX"}` | Renvoie des candidats avec clé et texte déchiffré |

Le solveur accepte trois modes : fournir `key` pour déchiffrer directement, fournir `keyLength` pour estimer une clé et déchiffrer, ou omettre les deux pour essayer les longueurs 2 à 10. Dans le dernier mode, choisissez le candidat dont le texte est lisible. Le solveur répond comme celui du TP1 avec une liste `candidates`.

Pour envoyer un fichier texte avec longueur connue, utilisez `/api/vigenere/break/upload` avec les champs multipart `file` et `keyLength`. Pour le bonus, utilisez `/api/vigenere/solve/upload` avec seulement `file`; le serveur renvoie les candidats des longueurs 2 à 10. Les fichiers sont limités à 1 MiB. Swagger UI affiche un sélecteur de fichier pour ces routes.

Le module et les tests associés se trouvent dans `cipher/vigenere.go` et `cipher/cipher_test.go`. Les routes sont intégrées dans `internal/api/handler.go` et décrites dans `docs/openapi.yaml`.
