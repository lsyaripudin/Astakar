import { defineStore } from "pinia";
import authApi from "../../api/authApi";
import { useNotificationStore } from "./notification";

const STORAGE_ACCESS_TOKEN = 'accessToken';

export const useAuthStore = defineStore("auth", {
  state: () => ({
    token: null,
    tokenType: null,
    username: null,
  }),
  getters: {
    getToken(state) {
      return state.token && state.tokenType ? `${state.tokenType} ${state.token}` : "";
    },
    loggedIn(state) {
      return !!state.token;
    }
  },
  actions: {
    async login(email, password) {
      try {
        const user = await authApi.login(email, password)

        this.setUser(user);
        this.saveState(user);

        const notificationStore = useNotificationStore();
        notificationStore.success('Sukses Login');

        return Promise.resolve(user);
      } catch (error) {
        return Promise.reject(error);
      }
    },
    setUser(user) {
      if (user && typeof user === 'object') {
        this.token = user.token || null;
        this.tokenType = user.tokenType || null;
        this.username = user.username || null;
      } else {
        this.token = null;
        this.tokenType = null;
        this.username = null;
      }
    },
    saveState(user) {
      if (user && user.token) {
        const data = {
          token: user.token,
          tokenType: user.tokenType,
          username: user.username,
        }
        window.localStorage.setItem(STORAGE_ACCESS_TOKEN, JSON.stringify(data))
      } else {
        window.localStorage.removeItem(STORAGE_ACCESS_TOKEN)
      }
    },
    loadState() {
      try {
        const data = window.localStorage.getItem(STORAGE_ACCESS_TOKEN);
        if (!data) {
          this.setUser(null);
          return;
        }
        const user = JSON.parse(data);
        if (user && user.token) {
          this.setUser(user);
        } else {
          this.setUser(null);
        }
      } catch (e) {
        this.setUser(null);
      }
    },
    logout() {
      this.setUser(null);
      window.localStorage.removeItem(STORAGE_ACCESS_TOKEN);
    }
  //   register({ username, email, password } = {}) {
  //     return getFirebaseBackend().registerUser(username, email, password).then((response) => {
  //       const user = response
  //       // this.setUser(user)
  //       this.validate()
  //       return user
  //     });
  //   },
  //   resetPassword({ email } = {}) {
  //     return getFirebaseBackend().forgetPassword(email).then((response) => {
  //       const message = response.data
  //       this.validate()

  //       return message
  //     });
  //   },
  //   logOut() {
  //     this.setUser(null)
  //     return new Promise((resolve, reject) => {
  //       getFirebaseBackend().logout().then(() => {
  //           resolve(true);
  //       }).catch((error) => {
  //           reject(this._handleError(error));
  //       })
  //     });
  //   },
  },
})
