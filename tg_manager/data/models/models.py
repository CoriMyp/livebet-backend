from dataclasses import dataclass


@dataclass
class Employee:
	_user_id: int
	_name: str | None
	_group_id: int | None
	_is_admin: bool
	_can_manage_bets: bool
	_daily_deletions: int
	_deletions: int
	_token: str

	@property
	def user_id(self):
		return self._user_id

	@property
	def name(self):
		return self._name

	@name.setter
	def name(self, name: str):
		self._name = name
		self.save()

	@property
	def group_id(self):
		return self._group_id

	@group_id.setter
	def group_id(self, group_id: int):
		self._group_id = group_id
		self.save()

	@property
	def daily_deletions(self):
		return self._daily_deletions

	@daily_deletions.setter
	def daily_deletions(self, daily_deletions: int):
		self._daily_deletions = daily_deletions
		self.save()

	@property
	def deletions(self):
		return self._deletions

	@deletions.setter
	def deletions(self, deletions: int):
		self._deletions = deletions
		self.save()

	@property
	def is_admin(self):
		return self._is_admin

	@is_admin.setter
	def is_admin(self, is_admin: bool):
		self._is_admin = is_admin
		self.save()

	@property
	def can_manage_bets(self):
		return self._can_manage_bets

	@can_manage_bets.setter
	def can_manage_bets(self, can_manage_bets: bool):
		self._can_manage_bets = can_manage_bets
		self.save()

	@property
	def token(self):
		return self._token

	@token.setter
	def token(self, token: str):
		self._token = token
		self.save()

	def remove(self):
		from modules import db
		db.delete_employee(self.user_id)

	def block(self):
		from modules import db
		db.add_blocked_user(self.user_id)
		self.remove()

	def save(self):
		from modules import db
		db.update_employee(self)


@dataclass
class WaitingUser:
	id: int
	name: str

	def remove(self):
		from modules import db
		db.delete_waiting_user(self.id)

	def block(self):
		from modules import db
		db.add_blocked_user(self.id)
		self.remove()


@dataclass
class BlockedUser:
	id: int

	def unblock(self):
		from modules import db
		db.delete_blocked_user(self.id)
