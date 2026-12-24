// The browser floor: Safari 16.4, Chrome 111, Firefox 128 (what Tailwind CSS 4
// needs). color-mix() rules out Chrome below 111, and CSSPropertyRule (the
// @property rule) rules out Safari below 16.4 and Firefox below 128.
//
// Kept out of the bundle and in ES5: an old browser cannot parse the bundle, and
// one that can must not start the app. src/app/main.tsx mounts only into #root.
(function () {
  var css = window.CSS;
  if (
    css &&
    css.supports &&
    css.supports("color", "color-mix(in srgb, red, blue)") &&
    window.CSSPropertyRule
  ) {
    return;
  }
  var root = document.getElementById("root");
  root.parentNode.removeChild(root);
  document.getElementById("unsupported").removeAttribute("hidden");
})();
