import { newInstance } from './rest';

const forums = newInstance('/forums');

async function getForums(limit) {
  return (await forums.get(''), { params: { limit } }).data;
}

async function getForum(id) {
  return (await forums.get(`/${id}`)).data;
}

async function getPostsForForum(id) {
  return (await forums.get(`/${id}/posts`)).data;
}

async function getUsersForForum(id) {
  return (await forums.get(`/${id}/users`)).data;
}

async function createForumPost(forumid, formData) {
  forums.post(`/${forumid}/posts/add`, formData);
}

async function createForum(formData) {
  return (await forums.post('', formData)).data;
}

async function solveForum(forumId, postId) {
  return (await forums.get(`/${forumId}/posts/${postId}`)).data;
}
async function changeForum(id, formData) {
  return await forums.post(`/${id}/change`, formData);
}

async function searchForForums(searchTerm) {
  return (await forums.get('/search', { params: { q: searchTerm } })).data;
}

async function deleteForum(id) {
  return await forums.delete(`/${id}/delete`);
}

export {
  getForums,
  getForum,
  getPostsForForum,
  getUsersForForum,
  createForumPost,
  createForum,
  solveForum,
  changeForum,
  searchForForums,
  deleteForum,
};
