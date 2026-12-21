# Crédits

Cette page liste les éléments créés par d'autres personnes que nous avons utilisés dans notre projet DataDex (Steam du Pauvre).

## Cœur animé des favoris

- **Source :** [Uiverse.io (catraco)](https://uiverse.io/catraco/plastic-moth-91)
- **Licence :** MIT Copyright catraco (Catraco).
- **Utilisation :** Bouton coeur pour ajouter/retirer un jeu à la liste de favoris.
- **Modifications :** Nous avons adapté le code CSS original à notre site :
    - connexion au système de favoris sans JavaScript
    - affichage dans une iframe pour que la page ne défile pas
    - désactivation de l'animation lorsque l'utilisateur préfère réduire les animations

    ## Interrupteur thème clair / sombre

- **Source** : From Uiverse.io by csemszepp - https://uiverse.io/csemszepp/curly-parrot-90
- **Licence** : MIT, Copyright (c) https://codepen.io/jkantner/pen/eYPYppR
- **Où** : le bouton de thème du header (`templates/layout.html`, bloc « bascule ») et ses styles (`static/style.css`, section « Interrupteur jour / nuit »).
- **Modifications** :
    - la case à cocher d'origine est remplacée par nos liens `/theme?mode=light` et `/theme?mode=dark`
    - l'animation se joue au chargement de la page qui suit le clic
    - la taille est adaptée au header
    - désactivation de l'animation lorsque l'utilisateur préfère réduire les animations