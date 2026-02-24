from locust import HttpUser, task, between


class APIUser(HttpUser):
    wait_time = between(1, 3)

    @task(2)
    def health_check(self):
        self.client.get('/health')

    @task(1)
    def list_items(self):
        self.client.get('/api/items')

    @task(1)
    def create_item(self):
        self.client.post('/api/items', json={'name': 'load-test-item'})
