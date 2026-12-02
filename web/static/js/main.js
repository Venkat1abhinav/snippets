
const activeLink = [...document.querySelectorAll("nav a")]
    .find(link => link.getAttribute("href") === window.location.pathname);

activeLink?.classList.add("live");
