import { newInstance } from './rest';

const users = newInstance('/users');

async function getUser(id) {
  return (await users.get(`/${id}`)).data;
}

async function getOwnedForums(id, limit) {
  return (await users.get(`/${id}/forums/owned`, { params: { limit } })).data;
}

async function getContributedForums(id, limit) {
  return (await users.get(`/${id}/forums/contributed`, { params: { limit } }))
    .data;
}

async function getContributedChallenges(id, limit) {
  return (await users.get(`/${id}/challenges`, { params: { limit } })).data;
}

async function getDiaries(id, limit) {
  return (await users.get(`/${id}/diaries`, { params: { limit } })).data;
}

async function changeUser(formData) {
  return (await users.post('/change', formData)).data;
}

export {
  getUser,
  getOwnedForums,
  getContributedForums,
  getContributedChallenges,
  getDiaries,
  changeUser,
};
