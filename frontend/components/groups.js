import {
    axiosHeadersJson, axiosHeadersPlainText,
    checkLoginState,
    handleApiRequest, handleApiRequestWithNotification,
    CommentGet, CommentPost, EventPost,
    axiosHeadersFormData,
} from './api.js';
import { chatComponent } from './chat.js';
import { showErrorNotification } from './notifications.js';
import { formatDate, isCommentValid, onFileChange, openPost } from './utils.js';


const mountPointId = document.getElementById('group-view-app') ? 'group-view-app' : 'groups-app';

document.addEventListener('DOMContentLoaded', async function () {
    const app = Vue.createApp(appConfig)
    const ui = app.mount(`#${mountPointId}`);

    const allUsers = await window.getAllUsers();
    ui.allUsers = allUsers
});


const appConfig = {
    data() {
        return {
            group: {
                members: [],
            },
            groups: [],
            newGroup: {
                title: '',
                description: ''
            },
            newPost: {
                title: '',
                body: '',
                selectedFile: null,
                groupId: null,
                comments: []
            },
            newEvent: {
                title: '',
                description: '',
                eventTime: ''
            },
            isLoggedIn: false,
            currentUserId: -1,
            groupStatuses: {},
            currentGroupStatus: null,
            joinRequests: {},
            memberGroups: [],
            loading: true,
            ImageExists: true,
            selectedFile: null,
            allUsers: [],
            invitedUsers: []
        };
    },
    async mounted() {
        const groupId = this.getGroupIdFromUrl();
        const currentUserId = await this.checkLoginState();
        this.isLoggedIn = currentUserId != null;

        if (!this.isLoggedIn) {
            showErrorNotification("You must be logged in to view this page.");
            return;
        }

        if (groupId && mountPointId === 'group-view-app') {
            this.newPost.groupId = parseInt(groupId);
            this.newEvent.groupId = parseInt(groupId);
            await this.fetchGroupData(groupId, this);
            await this.fetchGroupMembers(groupId, this);
            await this.fetchGroupPosts(groupId);
            await this.fetchGroupEvents(groupId);
            await this.fetchJoinRequests(groupId);
            await this.fetchInvitationsToGroup(groupId);
            this.loading = false;
            window.dispatchEvent(new CustomEvent('loading-complete'));
        } else {
            await this.fetchGroups();
            setTimeout(() => {
                this.loading = false;
            }, 50);
        }
    },
    methods: {
        checkLoginState,
        onFileChange,
        formatDate,
        isCommentValid,
        openPost,
        async fetchGroups() {
            const response = await handleApiRequest(() => axios.get('/api/getgroups'));
            if (response) {
                this.groups = response.data;
                this.groups.forEach(group => group.CreatorId === this.currentUserId && this.fetchJoinRequests(group.Id));
                this.fetchAllGroupStatuses();
            }
        },
        async fetchGroupData(groupId) {
            const response = await handleApiRequest(() => axios.post('/api/getgroup', groupId.toString(), axiosHeadersJson));
            if (response) this.group = response.data;
        },
        async fetchGroupMembers(groupId) {
            const response = await handleApiRequest(() => axios.post('/api/getgroupmembers', groupId.toString(), axiosHeadersJson));
            if (response) this.group.members = response.data;
        },
        async fetchGroupStatus(groupId) {
            const response = await handleApiRequest(() => axios.post('/api/getgroupstatus', groupId.toString(), axiosHeadersJson));
            if (response) this.groupStatuses[groupId] = response.data;
        },
        async fetchAllGroupStatuses() {
            await Promise.all(this.groups.map(group => this.fetchGroupStatus(group.Id)));
            this.memberGroups = this.groups.filter(group => this.groupStatuses[group.Id] === 3);
        },
        async fetchJoinRequests(groupId) {
            const response = await handleApiRequest(() => axios.post('/api/getgrouprequests', groupId.toString(), axiosHeadersPlainText));
            if (response) this.joinRequests[groupId] = response.data;
        },
        async fetchGroupPosts(groupId) {
            const { data } = await handleApiRequest(() => axios.post('/api/getgroupposts', groupId.toString(), axiosHeadersPlainText));
            this.group.posts = await Promise.all(data.map(async post => ({
                ...post,
                CreatorName: post.UserNickname || `${post.UserFirstName} ${post.UserLastName}`,
                comments: await CommentGet.fetchComments(post.Id)
            })));
        },
        async fetchGroupEvents(groupId) {
            const { data } = await handleApiRequest(() => axios.post('/api/getgroupevents', groupId.toString(), axiosHeadersJson));
            this.group.events = await Promise.all(data.map(async event => ({ ...event, participationStatus: (await axios.post('/api/geteventparticipantstatus', event.Id.toString(), axiosHeadersJson)).data })));
        },
        async fetchInvitationsToGroup(groupId) {
            const response = await handleApiRequest(() => axios.post('/api/getsentgroupinvites', groupId.toString(), axiosHeadersJson));
            if (response) this.invitedUsers[groupId] = response.data;
        },
        async createGroup() {
            await handleApiRequestWithNotification(() => axios.post('/api/creategroup', this.newGroup, axiosHeadersJson), 'Group created successfully.', 'Failed to create group.');
            await this.fetchGroups();
            this.resetForm();
        },
        async submitGroupEvent(groupId) {
            await EventPost.createEvent(groupId, this.newEvent);
            await this.fetchGroupEvents(this.group.Id);
        },
        async submitGroupPost() {
            const formData = new FormData();
            Object.entries(this.newPost).forEach(([key, value]) => formData.append(key, value));
            this.selectedFile && formData.append('images', this.selectedFile);
            await handleApiRequestWithNotification(() => axios.post('/api/createpost', formData, axiosHeadersFormData), 'Post created successfully.', 'Faield to create a post.');
            Object.assign(this.newPost, { title: '', body: '', image: null });
            await this.fetchGroupPosts(this.group.Id);
        },
        async submitGroupComment(postId) {
            const post = this.group.posts.find(post => post.Id === postId);
            const formData = new FormData();
            ['body', post.newComment, 'postId', postId].forEach((v, i, a) => i % 2 === 0 && formData.append(a[i], a[i + 1]));
            if (this.selectedFile) formData.append('images', this.selectedFile);
            await CommentPost.createComment(formData);
        
            [post.comments, post.newComment, this.selectedFile] = [await CommentGet.fetchComments(postId), '', null];
        },
        async submitGroupInvite(groupId, userId, accept) {
            const user = this.allUsers.find(user => user.Id === userId);
            const userNickname = user ? (user.Nickname || user.FirstName + ' ' + user.LastName) : 'User';
            await handleApiRequestWithNotification(() => axios.post('/api/invitetogroup', JSON.stringify({ groupId, userId, accept }), axiosHeadersJson), accept ? `Asked ${userNickname} to join the group! 🚀` : `Removed request to join the group for ${userNickname}`);
            await this.fetchInvitationsToGroup(groupId)
        },
        async cancelGroupInvite(groupId, userId) {
            const user = this.allUsers.find(user => user.Id === userId);
            const userNickname = user ? (user.Nickname || user.FirstName + ' ' + user.LastName) : 'User';
            await handleApiRequestWithNotification(() => axios.post('/api/cancelgroupinvite', JSON.stringify({ groupId, userId }), axiosHeadersJson), `Revoked invitation for ${userNickname}`);
            await this.fetchInvitationsToGroup(groupId);
        },
        async requestJoinGroup(groupId) {
            await handleApiRequestWithNotification(() => axios.post('/api/joingroup', groupId.toString(), axiosHeadersJson), 'Request to join group sent.', 'Failed to send join request.');
            await this.fetchGroupStatus(groupId);
            await this.fetchGroups()
        },
        async cancelJoinRequest(groupId) {
            await handleApiRequestWithNotification(() => axios.post('/api/leavegroup', groupId.toString(), axiosHeadersJson), 'Join request cancelled.', 'Failed to cancel join request.');
            await this.fetchGroupStatus(groupId);
        },
        async respondToJoinRequest(groupId, userId, accept) {
            await handleApiRequestWithNotification(() => axios.post('/api/invitetogroup', JSON.stringify({ groupId, userId, accept }), axiosHeadersJson), accept ? 'Request accepted.' : 'Request declined.', 'Failed to respond to join request.');
            await this.fetchGroupMembers(groupId);
            await this.fetchJoinRequests(groupId);
        },
        async respondToEvent(eventId, going) {
            await axios.post('/api/participateevent', { EventId: eventId, Going: going }, axiosHeadersJson);
            this.group.events = this.group.events.map(event => event.Id === eventId ? { ...event, participationStatus: going ? 2 : 1 } : event);
        },
        showJoinButton(groupId) {
            const status = this.groupStatuses[groupId];
            return status === 0;
        },
        groupStatusText(status) {
            switch (status) {
                case 0: return 'Not a member';
                case 1: return 'Pending Approval';
                case 2: return 'Invited to Join';
                case 3: return 'Member of the Group';
                default: return '';
            }
        },
        navigateToGroupPage(groupId) {
            window.location.href = `viewgroup.html?groupId=${groupId}`;
        },
        getGroupIdFromUrl() {
            const queryParams = new URLSearchParams(window.location.search);
            return queryParams.get('groupId');
        },
        resetForm() {
            this.newGroup.title = '';
            this.newGroup.description = '';
        },
        toggleRendering() {
            this.ImageExists = !this.ImageExists;
        },
        getNicknameById(senderId) {
            const member = this.group.members.find(member => member.Id === senderId);
            return member ? (member.Nickname || (member.FirstName + ' ' + member.LastName)) : 'Unknown';
        },
        isUserInvited(groupId, userId) {
            if (!this.invitedUsers[groupId]) return false;
            return this.invitedUsers[groupId].some(invite => invite.Id === userId);
        },
    },
    computed: {
        availableGroups() {
            return this.groups.filter(group => this.groupStatuses[group.Id] !== 3);
        },
        nonGroupMembers() {
            if (this.group && this.group.members) {
                return this.allUsers.filter(user => !this.group.members.some(member => member.Id === user.Id));
            } else {
                return [];
            }
        }
    },
    components: {
        'chat-component': chatComponent
    }
};