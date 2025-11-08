import psycopg2
from data import models
from datetime import datetime as dt, timedelta as td
from typing import List


class PostgresDB:
	def __init__(self, conn):
		self.conn = conn
		self.cursor = self.conn.cursor()

	@classmethod
	def connect(cls, host: str, port: str, user: str, password: str, dbname: str, sslmode: str) -> 'PostgresDB':
		conn_str = f"host={host} port={port} user={user} password={password} dbname={dbname} sslmode={sslmode}"
		conn = psycopg2.connect(conn_str)
		return cls(conn)

	# DAILY CHECKUP BETS
	def get_yesterday_bets(self) -> List[models.LogBetAccept]:
		yesterday = dt.now().date() - td(days=1)
		query = """
		SELECT key_match, key_outcome, data, correct_data, percent, created_at, ev_profit, real_profit, user_id
		FROM calculator.log_bet_accept
		WHERE DATE(created_at) = %s
		"""
		bets = []

		self.cursor.execute(query, (yesterday,))
		for row in self.cursor.fetchall():
			key_match, key_outcome, data_json, correct_data_json, percent, created_at, ev_profit, real_profit, user_id = row

			bet = models.LogBetAccept(
				key_match=key_match,
				key_outcome=key_outcome,
				data=data_json,
				correct_data=correct_data_json,
				percent=percent,
				created_at=created_at,
				ev_profit=(float(ev_profit) if ev_profit is not None else None),
				real_profit=(float(real_profit) if real_profit is not None else None),
				user_id=user_id
			)
			bets.append(bet)

		return bets

	def get_bets_by_filters(self, is_live: bool | None, sport: str | None, bookmaker: str | None) -> List[models.LogBetAccept]:
		is_live = ("true" if is_live else "false") if is_live is not None else None
		query = f"""
		SELECT data, ev_profit, real_profit
		FROM calculator.log_bet_accept
		WHERE real_profit IS NOT NULL
			{f" AND is_live = {is_live}" if is_live is not None else ""}
			{f" AND sport = '{sport}'" if sport else ""}
			{f" AND bookmaker = '{bookmaker}'" if bookmaker else ""}
		"""
		bets = []

		self.cursor.execute(query, (is_live, sport))
		for row in self.cursor.fetchall():
			key_match, key_outcome, data_json, correct_data_json, percent, created_at, ev_profit, real_profit, user_id = row

			bet = models.LogBetAccept(
				key_match=key_match,
				key_outcome=key_outcome,
				data=data_json,
				correct_data=correct_data_json,
				percent=percent,
				created_at=created_at,
				ev_profit=(float(ev_profit) if ev_profit is not None else None),
				real_profit=(float(real_profit) if real_profit is not None else None),
				user_id=user_id
			)
			bets.append(bet)

		return bets

	# MANAGE BETS
	def get_bet_by_key_outcome(self, key_outcome: str) -> models.LogBetAccept | None:
		query = """
		SELECT key_match, key_outcome, data, correct_data, percent, created_at, ev_profit, real_profit, user_id
		FROM calculator.log_bet_accept
		WHERE key_outcome = %s
		"""
		
		self.cursor.execute(query, (key_outcome,))
		row = self.cursor.fetchone()
		if row:
			key_match, key_outcome, data_json, correct_data_json, percent, created_at, ev_profit, real_profit, user_id = row
			return models.LogBetAccept(
				key_match=key_match,
				key_outcome=key_outcome,
				data=data_json,
				correct_data=correct_data_json,
				percent=percent,
				created_at=created_at,
				ev_profit=(float(ev_profit) if ev_profit is not None else None),
				real_profit=(float(real_profit) if real_profit is not None else None),
				user_id=user_id
			)
		return None

	def update_bet_result(self, key_outcome: str, ev_profit: float, real_profit: float):
		query = """
		UPDATE calculator.log_bet_accept
		SET ev_profit = %s, real_profit = %s
		WHERE key_outcome = %s
		"""
		
		self.cursor.execute(query, (ev_profit, real_profit, key_outcome))
		self.conn.commit()

	def delete_bet(self, key_outcome: str):
		query = """
		DELETE FROM calculator.log_bet_accept
		WHERE key_outcome = %s
		"""
		
		self.cursor.execute(query, (key_outcome,))
		self.conn.commit()

	# DELETING PAIRS
	def get_bookmakers(self) -> List[str]:
		query = """
		SELECT DISTINCT bookmaker_name
		FROM analyzer.leagues
		ORDER BY bookmaker_name
		"""
		
		self.cursor.execute(query)
		return [row[0] for row in self.cursor.fetchall()]

	def get_sports(self) -> List[str]:
		query = """
		SELECT DISTINCT sport_name
		FROM analyzer.leagues
		ORDER BY sport_name
		"""

		self.cursor.execute(query)
		return [row[0] for row in self.cursor.fetchall()]

	def find_team_pairs_by_name_and_bookmakers(self, team_name: str,
	                                           bookmaker1: str, bookmaker2: str) -> List[models.Team]:
		query = """
		SELECT tm.uuid, tm.team1_id, tm.team2_id, t1.team_name as t1_name, t2.team_name as t2_name
		FROM analyzer.teams_merge as tm
		JOIN analyzer.teams t1 ON tm.team1_id = t1.id
		JOIN analyzer.teams t2 ON tm.team2_id = t2.id
		JOIN analyzer.leagues l1 ON t1.league_id = l1.id
		JOIN analyzer.leagues l2 ON t2.league_id = l2.id
		WHERE (t1.team_name ILIKE %s OR t2.team_name ILIKE %s)
		AND ((l1.bookmaker_name = %s AND l2.bookmaker_name = %s))
		ORDER BY t1.team_name, t2.team_name
		LIMIT 20
		"""
		
		self.cursor.execute(query, (f"%{team_name}%", f"%{team_name}%", bookmaker1, bookmaker2))
		teams = [models.Team(*row) for row in self.cursor.fetchall()]

		if not teams:
			self.cursor.execute(query, (f"%{team_name}%", f"%{team_name}%", bookmaker2, bookmaker1))
			teams = [models.Team(*row) for row in self.cursor.fetchall()]

		return teams

	def find_league_pairs_by_name_and_bookmakers(self, league_name: str,
	                                             bookmaker1: str, bookmaker2: str) -> List[models.League]:
		query = """
		SELECT lm.id, l1.league_name, l2.league_name, l1.bookmaker_name, l2.bookmaker_name
		FROM analyzer.leagues_merge AS lm
		JOIN analyzer.leagues l1 ON lm.league1_id = l1.id
		JOIN analyzer.leagues l2 ON lm.league2_id = l2.id
		WHERE (l1.league_name ILIKE %s OR l2.league_name ILIKE %s)
		AND ((l1.bookmaker_name = %s AND l2.bookmaker_name = %s))
		ORDER BY l1.league_name, l2.league_name
		LIMIT 20
		"""
		
		self.cursor.execute(query, (f"%{league_name}%", f"%{league_name}%", bookmaker1, bookmaker2))
		leagues = [models.League(*row) for row in self.cursor.fetchall()]

		if not leagues:
			self.cursor.execute(query, (f"%{league_name}%", f"%{league_name}%", bookmaker2, bookmaker1))
			leagues = [models.League(*row) for row in self.cursor.fetchall()]

		return leagues

	def delete_league_pair(self, id: int) -> bool:
		query = "DELETE FROM analyzer.leagues_merge WHERE id = %s"
		
		self.cursor.execute(query, (id,))
		self.conn.commit()
		return self.cursor.rowcount > 0

	def delete_team_pair(self, uuid: str) -> bool:
		query = "DELETE FROM analyzer.teams_merge WHERE uuid = %s"
		
		self.cursor.execute(query, (uuid,))
		self.conn.commit()
		return self.cursor.rowcount > 0

	# EMPLOYEES
	def add_employee(self, user_id: int, name: str) -> models.Employee:
		employee = self.get_employee(user_id)
		if not employee:
			query = "INSERT INTO manager.employees (user_id, name) VALUES (%s, %s)"

			self.cursor.execute(query, (user_id, name))
			self.conn.commit()
			return models.Employee(user_id, name, None, False, False, 0, 0, "")
		return employee

	def get_employee(self, user_id: int) -> models.Employee | None:
		query = "SELECT * FROM manager.employees WHERE user_id = %s"

		self.cursor.execute(query, (user_id,))
		row = self.cursor.fetchone()
		if row:
			return models.Employee(*row)
		return None

	def get_employee_by_token(self, token: str) -> models.Employee | None:
		query = "SELECT * FROM manager.employees WHERE token = %s"

		self.cursor.execute(query, (token,))
		row = self.cursor.fetchone()
		if row:
			return models.Employee(*row)
		return None

	def update_employee(self, employee: models.Employee):
		query = """UPDATE manager.employees SET
					name = %s, group_id = %s, is_admin = %s, can_manage_bets = %s, daily_deletions = %s, deletions = %s, token = %s
					WHERE user_id = %s"""
		
		self.cursor.execute(query, (
			employee.name, employee.group_id, employee.is_admin,
			employee.can_manage_bets, employee.daily_deletions, employee.deletions, employee.token,
			employee.user_id))
		self.conn.commit()

	def get_all_employees(self) -> List[models.Employee]:
		query = "SELECT * FROM manager.employees"
		
		self.cursor.execute(query)
		return [models.Employee(*row) for row in self.cursor.fetchall()]

	def get_all_admins(self) -> List[models.Employee]:
		employees = self.get_all_employees()
		return [employee for employee in employees if employee.is_admin]

	def delete_employee(self, user_id: int):
		query = "DELETE FROM manager.employees WHERE user_id = %s"
		
		self.cursor.execute(query, (user_id,))
		self.conn.commit()

	# WAITING USERS
	def add_waiting_user(self, user_id: int, name: str) -> models.WaitingUser:
		waiting_user = self.get_waiting_user(user_id)
		if not waiting_user:
			query = "INSERT INTO manager.waiting_users (id, name) VALUES (%s, %s)"
			
			self.cursor.execute(query, (user_id, name))
			self.conn.commit()
			return models.WaitingUser(user_id, name)
		return waiting_user

	def get_waiting_user(self, user_id: int) -> models.WaitingUser | None:
		query = "SELECT * FROM manager.waiting_users WHERE id = %s"
		
		self.cursor.execute(query, (user_id,))
		row = self.cursor.fetchone()
		if row:
			return models.WaitingUser(row[0], row[1])
		return None

	def get_all_waiting_users(self) -> List[models.WaitingUser]:
		query = "SELECT * FROM manager.waiting_users"
		
		self.cursor.execute(query)
		return [models.WaitingUser(row[0], row[1]) for row in self.cursor.fetchall()]

	def delete_waiting_user(self, user_id: int):
		query = "DELETE FROM manager.waiting_users WHERE id = %s"
		
		self.cursor.execute(query, (user_id,))
		self.conn.commit()

	# BLOCKED USERS
	def add_blocked_user(self, user_id: int):
		query = "INSERT INTO manager.blocked_users (id) VALUES (%s)"
		
		self.cursor.execute(query, (user_id,))
		self.conn.commit()

	def get_all_blocked_users(self) -> List[models.BlockedUser]:
		query = "SELECT * FROM manager.blocked_users"
		
		self.cursor.execute(query)
		return [models.BlockedUser(row[0]) for row in self.cursor.fetchall()]

	def get_blocked_user(self, user_id: int) -> models.BlockedUser | None:
		query = "SELECT * FROM manager.blocked_users WHERE id = %s"
		
		self.cursor.execute(query, (user_id,))
		row = self.cursor.fetchone()
		if row:
			return models.BlockedUser(row[0])
		return None

	def delete_blocked_user(self, user_id: int):
		query = "DELETE FROM manager.blocked_users WHERE id = %s"
		
		self.cursor.execute(query, (user_id,))
		self.conn.commit()

	# TIME CONTROL
	def add_work_time(self, user_id: int, time: int):
		date = dt.today().date()
		query = "INSERT INTO manager.working_time (user_id, working_date, working_seconds) VALUES (%s, %s, %s)"
		
		self.cursor.execute(query, (user_id, date, time))
		self.conn.commit()

	def get_work_time(self, user_id: int, date) -> int:
		query = "SELECT working_seconds FROM manager.working_time WHERE working_date = %s AND user_id = %s"
		
		self.cursor.execute(query, (date, user_id))
		row = self.cursor.fetchall()
		if row:
			sum_time = 0
			for time in row:
				sum_time += time[0]
			return sum_time
		return 0

	# MISSED BETS
	def check_missed_bet(self, key_match: str) -> bool:
		query = "SELECT key_match FROM calculator.log_bet_accept WHERE key_match = %s"
		
		self.cursor.execute(query, (key_match,))
		row = self.cursor.fetchone()
		if row:
			return True
		return False

	def close(self):
		self.conn.close()
