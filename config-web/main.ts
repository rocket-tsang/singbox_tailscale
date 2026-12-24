import { mount } from "svelte";
import App from "./App.svelte";
try {
  document.documentElement.classList.toggle("light", localStorage.getItem("sbts-theme") === "light");
} catch {}
mount(App, { target: document.querySelector("#app")! });
