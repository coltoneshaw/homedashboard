// The wall's background before the app has drawn anything: the color the
// last theme painted on this screen (WallScreen keeps it), so a reload or a
// new version never opens on white. A color, nothing about anyone.
try {
  var ground = localStorage.getItem('wall.ground');
  if (ground && /^rgba?\([0-9., ]+\)$/.test(ground)) {
    document.documentElement.style.backgroundColor = ground;
  }
} catch (error) {
  // A browser that keeps nothing opens on its own background.
}
