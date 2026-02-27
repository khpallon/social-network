import { chatComponent } from './chat.js';
import { getUserId } from './utils.js';
import { checkLoginState, fetchFollowStatus, handleApiRequest } from './api.js';
import { showErrorNotification } from './notifications.js';

const GetAllUsers = {
    data() {
        return {
            allUsers: [],
            showChat: false,
            currentReceiverId: null,
            followStatuses: {},
            currentUserId: null
        };
    },
    async mounted() {
        this.fetchAllUsersAndFollowStatus();
    },
    methods: {
        getUserId,
        fetchFollowStatus,
        async fetchAllUsersAndFollowStatus() {
            const [response, currentUserId] = await Promise.all([ handleApiRequest(() => axios.get('/api/getusers')), checkLoginState()]);
            this.currentUserId = currentUserId;
            this.allUsers = response.data.filter(user => currentUserId === null || user.Id !== currentUserId);
            this.followStatuses = Object.fromEntries(await Promise.all(this.allUsers.map(async user => 
                [user.Id, (await this.fetchFollowStatus(user.Id)).Outgoing === 2 || (await this.fetchFollowStatus(user.Id)).Incoming === 2])));
        },
        async openChatWithUser(receiverId) {
            if (!this.followStatuses[receiverId]) {
                showErrorNotification("Users should be able to send private messages to other users that they are following or being followed, in other words, at least one of the users must be following the other.");
                return;
            }
            if (this.currentReceiverId === receiverId && this.showChat) {
                this.showChat = false;
            } else {
                this.currentReceiverId = receiverId;
                this.showChat = true;
            }
            window.dispatchEvent(new CustomEvent('loading-complete'));
            window.dispatchEvent(new CustomEvent('chat-opened', { detail: { receiverId } }));
        },
        openUserProfile(userId) {
            window.location.href = `../html/userprofile.html?userId=${userId}`;
        },
        getNicknameById(senderId) {
            if (senderId === this.currentUserId) {
                return "Me"; 
            }
            const user = this.allUsers.find(user => user.Id === senderId);
            return user ? (user.Nickname || `${user.FirstName} ${user.LastName}`) : 'Unknown';
        }
    },
    components: {
        'chat-component': chatComponent
    }
};

window.userListApp = Vue.createApp(GetAllUsers);
userListApp.mount("#userlist");
window.getAllUsers = async () => {
    const response = await handleApiRequest(() => axios.get('/api/getusers'));
    return response.data;
};
