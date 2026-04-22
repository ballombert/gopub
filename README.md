# GoPub - WriteFreely Publisher

Application Go pour publier des articles sur une instance WriteFreely.

## Installation

```bash
go build -o gopub
```

## Usage

### Options disponibles:
- `-alias` : Alias WriteFreely (requis)
- `-pass` : Mot de passe WriteFreely (requis)
- `-url` : URL de base de l'instance WriteFreely (défaut: https://beatrice.allombert.fr)
- `-title` : Titre de l'article (requis)
- `-body` : Contenu de l'article
- `-file` : Chemin vers un fichier markdown à publier

### Exemples

**Publier avec du contenu direct:**
```bash
./gopub -alias beatrice -pass "votre_mot_de_passe" \
  -title "Mon premier article" \
  -body "Bonjour depuis GoPub!"
```

**Publier depuis un fichier:**
```bash
./gopub -alias beatrice -pass "votre_mot_de_passe" \
  -title "Mon article" \
  -file article.md
```

**Lire depuis stdin:**
```bash
cat article.md | ./gopub -alias beatrice -pass "votre_mot_de_passe" \
  -title "Mon article"
```

**Utiliser une instance WriteFreely différente:**
```bash
./gopub -alias beatrice -pass "votre_mot_de_passe" \
  -url "https://write.example.com" \
  -title "Test" \
  -body "Contenu test"
```

## Fonctionnalités

- ✓ Authentification automatique avec token
- ✓ Publication d'articles avec titre et contenu
- ✓ Support des fichiers markdown
- ✓ Support de la lecture depuis stdin
- ✓ Affichage de l'ID du post et de l'URL
- ✓ Gestion des erreurs complète
