import { showNotification, showErrorNotification } from "./notifications.js";
import { adjustButtonVisibility } from "./utils.js";

const app = Vue.createApp({
  // data, functions
  // template: "<h2>Template example</h2>"

  data() {
    return {
      //accepts any type of data
      email: "",
      password: "",
      systemMsg: ""
    };
  },
  methods: {
    netBeans() {
      let data = {
        Email: this.email,
        Password: this.password,
      };

      axios
        .post('/api/login', data)
        .then(response => {
          console.log(response.data);
          let responseData = response.data;
          console.log(data);
          this.systemMsg = responseData.message;

          document.cookie = "session=" + responseData.session + "; path=/";
          adjustButtonVisibility();
        });
    },
    handleEnterKey(event) {
      if (event.key === 'Enter') {
        this.netBeans();
      }
    }
  },
  watch: {
    systemMsg(newMsg) {
      if (newMsg === 'Logged in, yay') {
        showNotification("welcome to the macdonal")
      } else {
        showErrorNotification(newMsg);
      }
    }
  }
});

//mounts #app div
app.mount("#app");