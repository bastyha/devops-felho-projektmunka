import { newInstance } from './rest';

const posts = newInstance('/posts');

async function deletePost(id) {
  await posts.delete(`/${id}`);
}

async function changePost(id, formData) {
  await posts.post(`/${id}/change`, formData);
}

async function searchForPosts(searchTerm) {
  return (await posts.get('/search', { params: { q: searchTerm } })).data;
}

export { deletePost, searchForPosts, changePost };
