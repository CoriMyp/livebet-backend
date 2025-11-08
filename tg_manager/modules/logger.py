import os
from datetime import datetime as dt


class Logger:
	def __init__(self):
		self.main_logs_path = "logs/main_logs"
		self.dev_logs_path = "logs/dev_logs"


	def today_date(self):
		return dt.now().strftime("%d-%m-%Y")

	def time_now(self):
		return dt.now().strftime("%H:%M:%S")

	def is_exists(self, path):
		return os.path.exists(path)

	def log_action(self, user_id, text):
		path = f"{self.main_logs_path}/{self.today_date()}.txt"
		if not self.is_exists(path):
			with open(f"{path}", "w") as file:
				file.write("")

		from modules import db
		with open(f"{path}", "a") as file:
			employee = db.get_employee(user_id)
			file.write(f"{self.time_now()} [{employee.name}] {text}\n")

	def get_main_logs_by_date(self, date):
		path = f"{self.main_logs_path}/{date}.txt"
		if self.is_exists(path):
			return path

	def log(self, text):
		path = f"{self.dev_logs_path}/{self.today_date()}.txt"
		if not self.is_exists(path):
			with open(f"{path}", "w") as file:
				file.write("")

		with open(f"{self.dev_logs_path}/{self.today_date()}.txt", "a") as file:
			file.write(f"{self.time_now()} {text}\n")

	def get_dev_logs_by_date(self, date):
		path = f"{self.dev_logs_path}/{date}.txt"
		if self.is_exists(path):
			return path


