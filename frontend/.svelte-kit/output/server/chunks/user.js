import { w as writable } from "./index.js";
const initialUser = {
  id: "",
  username: "Guest",
  role: "editor"
};
function createUserStore() {
  const { subscribe, set, update } = writable(initialUser);
  return {
    subscribe,
    setRole: (role) => {
      return;
    },
    setName: (username) => {
      return;
    },
    init: () => {
    }
  };
}
const user = createUserStore();
export {
  user as u
};
