axios.defaults.withCredentials = true;
import { showErrorNotification, showNotification } from "./notifications.js";
import { onFileChange } from "./utils.js";

const app = Vue.createApp({
  // data, functions
  // template: "<h2>Template example</h2>"

  data() {
    return {
      //accepts any type of data
      email: "",
      nickname: "",
      firstName: "",
      lastName: "",
      password: "",
      dob: "",
      about: "",
      systemMsg: "",
      selectedFile: null,
    };
  },
  methods: {
    onFileChange,
    netBeans() {
      let formData = new FormData(); {
        formData.append('email', this.email)
        formData.append('nickname', this.nickname)
        formData.append('firstName', this.firstName)
        formData.append('lastName', this.lastName)
        formData.append('password', this.password)
        formData.append('age', this.dob)
        formData.append('about', this.about)
        formData.append('images', this.selectedFile)
      };

      axios
        .post('/api/register', formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      })
        .then(response => (this.systemMsg = response.data));


      console.log(formData);
    },
  },
  watch: {
    systemMsg(newMsg) {
      if (newMsg === 'Account created') {
        showNotification(newMsg);
        window.location = "/html/login.html";
      } else {
        showErrorNotification(newMsg);
      }
    }
  }
});

//mounts #app div
app.mount("#app");