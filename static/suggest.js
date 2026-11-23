// Suggestions de recherche (comme sur Google).
// Ce script AFFICHE seulement ce que le serveur Go renvoie sur /suggestions?q=...
// Il ne filtre, ne trie et ne compte rien : tout le traitement est fait en Go.
(() => {
  const input = document.getElementById('hq');
  const list = document.getElementById('sug');
  if (!input || !list) return;

  let items = [], sel = -1, timer, ctrl;

  function hide() {
    list.hidden = true;
    list.replaceChildren();
    sel = -1;
    input.setAttribute('aria-expanded', 'false');
  }

  function render() {
    list.replaceChildren();
    if (items.length === 0) { hide(); return; }
    for (const g of items) {
      const li = document.createElement('li');
      li.setAttribute('role', 'option');
      const a = document.createElement('a');
      a.href = '/jeu?id=' + encodeURIComponent(g.id);
      const nom = document.createElement('span');
      nom.className = 'nom';
      nom.textContent = g.title;                 // textContent : jamais de HTML injecté
      const small = document.createElement('small');
      small.textContent = g.genre;
      nom.append(small);
      const nb = document.createElement('span');
      nb.className = 'nb';
      nb.textContent = g.players ? g.players + ' en ligne' : '';
      a.append(nom, nb);
      li.append(a);
      list.append(li);
    }
    list.hidden = false;
    input.setAttribute('aria-expanded', 'true');
  }

  input.addEventListener('input', () => {
    clearTimeout(timer);
    const q = input.value.trim();
    if (!q) { hide(); return; }
    timer = setTimeout(async () => {          // petit délai pour ne pas appeler le serveur à chaque lettre
      if (ctrl) ctrl.abort();
      ctrl = new AbortController();
      try {
        const r = await fetch('/suggestions?q=' + encodeURIComponent(q), { signal: ctrl.signal });
        if (!r.ok) { hide(); return; }
        items = await r.json();
        sel = -1;
        render();
      } catch (e) { /* requête annulée ou serveur coupé : on n'affiche rien */ }
    }, 200);
  });

  input.addEventListener('keydown', (e) => {
    const links = [...list.querySelectorAll('a')];
    if (e.key === 'Escape') { hide(); return; }
    if (!links.length) return;
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      sel = (sel + (e.key === 'ArrowDown' ? 1 : -1) + links.length) % links.length;
      links.forEach((a, k) => a.setAttribute('aria-selected', k === sel));
    } else if (e.key === 'Enter' && sel >= 0) {
      e.preventDefault();
      links[sel].click();                      // sans sélection : le formulaire part vers /catalogue?q=...
    }
  });

  document.addEventListener('click', (e) => {
    if (!input.form.contains(e.target)) hide();
  });
})();
