import { showErrorNotification, showNotification } from "./notifications.js";
import { onFileChange } from "./utils.js";

const app = Vue.createApp({
  // data, functions
  // template: "<h2>Template example</h2>"

  data() {
    return {
      //accepts any type of data
      title: "",
      body: "",
      users:[],
      selectedUsers:[],
      userId: null,
      visibility: 0,
      selectedFile: null,
      viewers: [],
      systemMsg: "",
    };
  },
  async mounted(){
    const response = await axios.get('/api/getusers');
    const currentUser = await axios.get('/api/currentuser');
    await this.removeLoggedInUser(response, currentUser)

    this.users = response.data;
  },
  methods: {
    onFileChange,
    netBeans() {
      let formData = new FormData();
      formData.append('title', this.title);
      formData.append('body', this.body);
      formData.append('groupId', 0);
      formData.append('viewers', this.viewers)
      formData.append('visibility', this.visibility);
      formData.append('images', this.selectedFile);

      axios.post('/api/createpost', formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      })
        .then(response => {
          let responseData = response.data;
          this.systemMsg = responseData.message;
        })
        .catch(error => {
          console.error(error);
        });
    },
    async addUser(){
      if (this.userId === null){
        return
      }
      this.viewers.push(this.userId);
      await this.displaySelectedUser(this.userId);
      await this.removeUserFromUsers(this.userId);
      this.userId = null
    },
    async removeLoggedInUser(response, currentUser){
      for (let i = 0; i < response.data.length; i++){
        if (currentUser.data === response.data[i].Id){
          response.data.splice(i, 1)
          return
        }
      }
    },
    async displaySelectedUser(userId){
      for (let i = 0; i < this.users.length; i++){
        if (userId === this.users[i].Id){
          this.selectedUsers.push(this.users[i])
          return
        }
      }
    },
    async removeUserFromUsers(userId){
      for (let i = 0; i < this.users.length; i++){
        if(userId === this.users[i].Id){
          this.users.splice(i, 1);
          break
        }
      }
      return
    }
  },
  watch: {
    systemMsg(newMsg) {
      if (newMsg === 'Post Created') {
        showNotification(newMsg);
        window.location = "/";
      } else {
        showErrorNotification(newMsg);
      }
    }
  }
});

//mounts #app div
app.mount("#app");