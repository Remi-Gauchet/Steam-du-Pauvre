# Crédits

Éléments repris d'autres auteurs dans le projet DataDex (Steam du Pauvre).

## Cœur animé des favoris

- **Origine** : From Uiverse.io by catraco - https://uiverse.io/catraco/plastic-moth-91
- **Licence** : MIT License, Copyright (c) catraco (Catraco)
- **Où** : le bouton cœur de la fiche d'un jeu (`templates/fiche.html`) et ses styles (`static/style.css`, section « Le cœur de la fiche »).
- **Modifications** : la case à cocher d'origine est remplacée par notre formulaire `POST /favori` (le site reste sans JavaScript) ; l'animation se déclenche avec le sélecteur CSS `:target` (ancre `#coeur-anime`) ; les couleurs suivent le thème clair/sombre du site ; l'animation est coupée si le visiteur a demandé moins d'animations (`prefers-reduced-motion`).

### Texte de la licence MIT

Copyright (c) catraco (Catraco)

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
