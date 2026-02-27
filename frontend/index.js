import { formatDOB } from "./components/utils.js";

const app = Vue.createApp({
  data() {
    return {
      post: [],
    };
  },

  async mounted() {

    const response = await axios.get('/api/getposts');
    this.post = response.data;
  },
  methods: {
    formatDOB,
    openPost(id){
      window.location.href = `/html/viewposts.html?postId=${id}`;
    }
    
  }

});

app.mount("#app");