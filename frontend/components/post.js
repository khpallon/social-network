import { handleApiRequest } from "./api.js";
import { formatDOB, isCommentValid } from "./utils.js";
import { onFileChange } from "./utils.js";

const app = Vue.createApp({
  // data, functions
  // template: "<h2>Template example</h2>"

  data() {
    return {
      //accepts any type of data
      postData: null,
      commentData: null,
      comment: "",
      ImageExists: true,
      isDataLoaded: false,
      selectedFile: null,
    };
  },
  async mounted() {
    const postId = await this.getCurrentPostId();
    await this.fetchPost(postId);
    await this.fetchComments(postId);

    this.isDataLoaded = true;

  },
  methods: {
    onFileChange,
    formatDOB,
    isCommentValid,
    toggleRendering() {
      this.ImageExists = !this.ImageExists;
  },
   handleEnterKey(event) {
      if (!this.isDataLoaded) {
        return;
      }
      if (event.key === 'Enter') {
        this.createComment(this.postData.Id);
      }
    },
    getCurrentPostId() {
      return parseInt(new URLSearchParams(window.location.search).get('postId')) || -1;
    },
    async createComment(postId) {
      let formData = new FormData()
        formData.append('body', this.comment)
        formData.append('postId' , postId)
        formData.append('images', this.selectedFile)

      if (!this.isCommentValid(this.comment)) return
      await axios.post('/api/createcomment', formData)
      .catch(error => {
        console.error('Error creating comment:', error);
      });
      await this.fetchComments(postId)
      this.comment = ''
      
    },
    async fetchPost(postId){
      const response = await handleApiRequest(() => axios.post('/api/getpost', postId));
      if (response){
        this.postData = response.data;
      }
    },
    async fetchComments(postId){
      const response = await handleApiRequest(() => axios.post('/api/getcomments', postId));
      if (response){
        this.commentData = response.data;
      }
    }
  }
});

app.mount("#app");

//mounts #app div

