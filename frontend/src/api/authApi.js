import api from './index'

export default {
  async login(username, password) {
    try {
      const { data: { data: { accessToken, expiredAt, username: responseUsername } } } = await api.post('/login', {
        username,
        password,
      })
      return {
        token: accessToken,
        tokenType: 'Bearer',
        expiresIn: expiredAt,
        username: responseUsername,
      };
    } catch (error) {
      throw new Error('Login failed. Please try again.', error);
    }
  },
}
