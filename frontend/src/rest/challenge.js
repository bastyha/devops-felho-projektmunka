import { newInstance } from './rest';

const challenges = newInstance('/challenges');

async function searchForChallenges(searchTerm) {
  return (await challenges.get('/search', { params: { q: searchTerm } })).data;
}

async function getChallenge(id) {
  return (await challenges.get(`/${id}`)).data;
}

async function getChallengers(id) {
  return (await challenges.get(`/${id}/challengers`)).data;
}

async function saveScores(id, scores) {
  return (await challenges.post(`/${id}/scores/update`, scores)).data;
}

async function updateChallenge(id, formData) {
  return (await challenges.post(`/${id}/update`, formData)).data;
}

async function createChallenge(formData) {
  return (await challenges.post(`/create`, formData)).data;
}

async function getCompatibleDiaries(id) {
  return (await challenges.get(`/${id}/diaries`)).data;
}

async function challengeWithDiary(challengeId, diaryId) {
  return (await challenges.post(`/${challengeId}/submit`, { diaryId })).data;
}

async function clearChallenge(challengeId, diaryId) {
  return (await challenges.post(`/${challengeId}/clear`, { diaryId })).data;
}

async function deleteChallenge(id) {
  return (await challenges.delete(`/${id}/delete`)).data;
}

export {
  searchForChallenges,
  getChallenge,
  getChallengers,
  saveScores,
  updateChallenge,
  createChallenge,
  challengeWithDiary,
  getCompatibleDiaries,
  clearChallenge,
  deleteChallenge,
};
