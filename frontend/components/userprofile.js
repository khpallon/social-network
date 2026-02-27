import { formatDOB, getUserId } from './utils.js';
import {
    handleApiRequestWithNotification, handleApiRequest,
    checkLoginState,
    axiosHeadersJson, axiosHeadersPlainText,
    fetchFollowStatus,
} from './api.js';

const UserProfile = {
    data() {
        return {
            userData: null,
            isCurrentUserProfile: false,
            followStatus: { Outgoing: null },
            followRequests: [],
            followers: [],
            following: [],
            isLoggedIn: false,
            userPosts: [],
            displayName: '',
            ImageExists: true,
        };
    },
    async mounted() {
        const userId = await this.getUserId();
        const currentUserId = await this.checkLoginState();
        await this.fetchUserData(userId);
        await this.fetchUserPosts(userId);

        this.isLoggedIn = currentUserId != null;
        this.isCurrentUserProfile = userId === currentUserId;
        this.displayName = this.userData.Nickname || `${this.userData.FirstName} ${this.userData.LastName}`;
        
        if (this.isCurrentUserProfile) {
            await this.fetchFollowRequests() 
            await this.fetchFollowers(userId) 
            await this.fetchFollowing(userId)
        } else {
            this.followStatus = await this.fetchFollowStatus(userId);
        }
    },
    methods: {
        formatDOB,
        checkLoginState,
        getUserId,
        fetchFollowStatus,
        async fetchUserData(userId) {
            const response = await handleApiRequest(() => axios.post('/api/getuserdata', userId.toString(), axiosHeadersPlainText));
            if (response) this.userData = response.data;
        },
        async fetchFollowRequests() {
            const response = await handleApiRequest(() => axios.get('/api/getfollowrequests'));
            if (response) this.followRequests = response.data;
        },
        async fetchFollowers(userId) {
            const response = await handleApiRequest(() => axios.post('/api/getfollowers', userId.toString(), axiosHeadersJson));
            if (response) this.followers = response.data;
        },
        async fetchFollowing(userId) {
            const response = await handleApiRequest(() => axios.post('/api/getfollowing', userId.toString(), axiosHeadersJson));
            if (response) this.following = response.data;
        },
        async fetchUserPosts(userId) {
            const response = await handleApiRequest(() => axios.post('/api/getuserposts', userId.toString(), axiosHeadersJson));
            if (response) this.userPosts = response.data;
        },
        async followUser() {
            await handleApiRequestWithNotification(() => handleFollowAction('follow', this.userData.Id), () => this.userData.Public ? `Followed ${this.displayName}.` : `Follow request sent to ${this.displayName}.`, 'Failed to send follow request.');
            this.followStatus = await this.fetchFollowStatus(this.userData.Id);
        },
        async unfollowUser() {
            await handleApiRequestWithNotification(() => handleFollowAction('unfollow', this.userData.Id), `Unfollowed ${this.displayName}.`, 'Failed sending unfollow request.');
            this.followStatus = await this.fetchFollowStatus(this.userData.Id);
        },
        async respondToFollowRequest(followerId, accept) {
            const payload = JSON.stringify({ FollowerID: followerId, Accept: accept });
            await handleApiRequestWithNotification(() => axios.post('/api/respondfollowrequest', payload, axiosHeadersJson), () => `Follow request ${accept ? 'accepted' : 'declined'} successfully`, 'Failed to respond to follow request.');
            await this.fetchFollowRequests();
            await this.fetchFollowers(this.userData.Id)
        },
        async togglePublic() {
            await handleApiRequestWithNotification(() => axios.post('/api/setpublic', (this.userData.Public ? 0 : 1).toString(), axiosHeadersPlainText), () => `Profile set to ${this.userData.Public ? 'private' : 'public'} successfully.`, 'Failed to change profile visibility.');
            this.userData.Public = !this.userData.Public;
        },
    }
};

async function handleFollowAction(action, userId) {
    const endpoint = `/api/${action}`;
    return await handleApiRequest(() => axios.post(endpoint, userId.toString(), axiosHeadersPlainText));
}

Vue.createApp(UserProfile).mount("#user-profile");
