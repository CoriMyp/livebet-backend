from string import ascii_lowercase
import random as rd
import asyncio
import json
import re
import requests
import hashlib

from data import messages, models, storage
from datetime import datetime as dt, timedelta as td
from modules import db


# MESSAGE UTILS
def escape_md(text: str) -> str:
	text = str(text)
	escape_chars = r"_*[]()~`>#+-=|{}.!"
	return "".join(f"\\{char}" if char in escape_chars else char for char in text)


def wrap_numbers(text: str) -> str:
	return re.sub(r'(-?\d+\.?\d*)', r'`\1`', text)


def generate_full_match_key(bookmaker, league_name, home_name, away_name, sport):
	parts = [bookmaker, league_name, home_name, away_name, sport]
	parts.sort()
	combined = "".join(parts)
	hash_obj = hashlib.md5(combined.encode())
	return hash_obj.hexdigest()


# PAIRS UTILS
async def get_league_pair(league_id: int, leagues: list[models.League]) -> models.League | None:
	league = [league for league in leagues if league.id == league_id]
	if any(league):
		return league[0]
	return None

async def get_team_pair(team_uuid: str, teams: list[models.Team]) -> models.Team | None:
	team = [team for team in teams if team.uuid == team_uuid]
	if any(team):
		return team[0]
	return None


# NOT COMPLETED BETS UTIL
async def check_bets_storage():
	while True:
		for bet in storage.BETS_STORAGE:
			if dt.now() - bet["created_at"] > td(minutes=1):
				await bet["bet_msg"].reply(
					"А вот здесь не заполненая ставка!",
					parse_mode="None"
				)

		await asyncio.sleep(300)


# DAILY UPDATE UTILS
async def daily_update_employees():
	employees = db.get_all_employees()

	for employee in employees:
		employee.deletions = employee.daily_deletions
		employee.token = "".join(
			[rd.choice(ascii_lowercase) for _ in range(10)]
		)


async def calculate_daily_checkup(group_id: int, user_id: int, bets):
	sum_placed = 0
	sum_profit = 0
	sum_roi = 0
	salary = 0

	for bet in bets:
		# если возврат, не считаем зп на эту ставку
		if bet.real_profit == 0:
			continue

		sum_placed += bet.data["sum"]
		sum_profit += bet.real_profit
		sum_roi += bet.correct_data["roi"]

		if bet.data["sum"] > 100:
			salary += (bet.data["sum"] - 100) * 0.11
		else:
			bet_salary = bet.correct_data["roi"] * 0.33
			salary += bet_salary if bet_salary < 7.5 else 7.5

	yesterday = dt.now() - td(days=1)
	work_time = db.get_work_time(user_id, yesterday.date())

	await messages.send_daily_checkup(
		group_id=group_id,
		bets=bets,
		sum_placed=sum_placed,
		sum_profit=sum_profit,
		sum_roi=sum_roi,
		salary=salary,
		work_time=work_time
	)


async def daily_checkup_bets():
	recent_bets = db.get_yesterday_bets()

	if not recent_bets:
		return

	# fill user_id = group_id
	employee_group = {
		employee.user_id: employee.group_id
		for employee in db.get_all_employees()
		if employee.group_id
	}

	# fill all bets by user_id
	all_bets = {
		user_id: [
			bet for bet in recent_bets
			if user_id == bet.user_id
		] for user_id in employee_group.keys()
	}

	# filling not_completed_bets by bet.user_id
	not_completed_bets = {
		user_id: [
			bet for bet in recent_bets
			if bet.user_id == user_id and bet.real_profit is None
		] for user_id in employee_group.keys()
	}

	# sending "good morning" to groups
	for group_id in employee_group.values():
		await messages.send_good_morning(group_id)

	for user_id, group_id in employee_group.items():
		await messages.send_count_bets(
			group_id=employee_group[user_id],
			count_all=len(all_bets[user_id]),
			count_not_completed=len(not_completed_bets[user_id])
		)

		if not_completed_bets[user_id]:
			await messages.send_not_completed_bets(
				group_id=employee_group[user_id],
				bets=not_completed_bets[user_id]
			)
			continue

		await calculate_daily_checkup(employee_group[user_id], user_id, all_bets[user_id])


async def checkup_bets(group_id: int):
	recent_bets = db.get_yesterday_bets()

	if not recent_bets:
		return

	# fill group_id = user_id
	group_employee = {
		employee.group_id: employee.user_id
		for employee in db.get_all_employees()
		if employee.group_id
	}

	user_id = group_employee.get(group_id)

	if not user_id:
		return

	# fill all bets by user_id
	all_bets = [
		bet for bet in recent_bets
		if user_id == bet.user_id
	]

	not_completed_bets = [
		bet for bet in recent_bets
		if bet.user_id == user_id and bet.real_profit is None
	]

	await messages.send_count_bets(
		group_id=group_id,
		count_all=len(all_bets),
		count_not_completed=len(not_completed_bets)
	)

	if not_completed_bets:
		await messages.send_not_completed_bets(
			group_id=group_id,
			bets=not_completed_bets
		)
		return

	await calculate_daily_checkup(group_id, user_id, all_bets)


# LOG BET
async def log_bet(pair, calculatedBet, sum, coef, time, userId):
	url = "http://localhost:7010/log-bet-accept"

	payload = {
		"pair": pair.model_dump(mode="json"),
		"bet": calculatedBet.model_dump(mode="json"),
		"sum": sum,
		"coef": coef,
		"time": time,
		"userId": userId
	}

	response = requests.post(url, data=json.dumps(payload), headers={"Content-Type": "application/json"})

	if response.status_code != 200:
		return False

	return True
