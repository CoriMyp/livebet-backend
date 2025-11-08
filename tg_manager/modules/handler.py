from pydantic import BaseModel
from fastapi import FastAPI, status
from fastapi.middleware.cors import CORSMiddleware

import random as rd

from data import models, storage, messages, utils
from datetime import datetime as dt

app = FastAPI()

app.add_middleware(
	CORSMiddleware,
	allow_origins=["*"],
	allow_methods=["GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"],
	allow_headers=[
		"Origin", "X-Requested-With", "Content-Type", "Accept", "Authorization", "Cookie",
		"Content-Length", "X-CSRF-Token", "Accept-Encoding", "Cache-Control"
	],
	expose_headers=["*"],
	allow_credentials=True,
	max_age=4 * 60 * 60,
)


@app.get("/health")
async def health_check():
	return status.HTTP_200_OK


class RequestLogBet(BaseModel):
	pair: models.PairOneOutcome
	bet: models.CalculatedBetWithUsers
	userId: int

@app.post("/log_bet")
async def log_bet(request: RequestLogBet):
	if not request.pair or not request.bet or not request.userId:
		return status.HTTP_400_BAD_REQUEST

	from . import db

	bet_id: str = ''.join([str(rd.randint(0, 9)) for _ in range(0, 10)])
	group_id = db.get_employee(request.userId).group_id

	if not group_id:
		return status.HTTP_400_BAD_REQUEST

	msg = await messages.send_bet(group_id, bet_id, request.pair)

	key_match = utils.generate_full_match_key(
		request.pair.first.bookmaker, request.pair.first.leagueName,
		request.pair.first.homeName, request.pair.first.awayName,
		request.pair.sportName
	)

	storage.BETS_STORAGE[bet_id] = {
		"key_match": key_match,
		"data": request,
		"created_at": dt.now(),
		"bet_msg": msg,
	}

	return status.HTTP_200_OK


class RequestWorkTime(BaseModel):
	userId: int
	time: int

@app.post("/work_time")
async def work_time(request: RequestWorkTime):
	if request.time is None and not request.userId:
		return status.HTTP_400_BAD_REQUEST

	if not storage.WORKERS.get(request.userId):
		storage.WORKERS[request.userId] = {
			"user_id": request.userId,
			"works": False,
			"filters": None,
		}

	if request.time == 0:
		storage.WORKERS[request.userId]["works"] = True
	else:
		from . import db
		db.add_work_time(request.userId, request.time)
		storage.WORKERS[request.userId]["works"] = False

	return status.HTTP_200_OK


class RequestFilters(BaseModel):
	userId: int
	filters: models.Filters

@app.post("/filters")
async def filters(request: RequestFilters):
	if not request.filters and not request.userId:
		return status.HTTP_400_BAD_REQUEST

	if not storage.WORKERS.get(request.userId):
		storage.WORKERS[request.userId] = {
			"user_id": request.userId,
			"works": False,
			"filters": None,
		}

	storage.WORKERS[request.userId]["filters"] = request.filters

	return status.HTTP_200_OK


class RequestMissedBet(BaseModel):
	key_match: str
	pair: models.PairOneOutcome

@app.post("/missed_bet")
async def missed_bet(request: RequestMissedBet):
	if not request.pair:
		return status.HTTP_400_BAD_REQUEST

	bets_hashes = [
		bet["key_match"] for bet in storage.BETS_STORAGE.values()
	]
	bets_hashes.extend(storage.MISSED_BETS_STORAGE)

	from . import db
	if not db.check_missed_bet(request.key_match) and request.key_match not in bets_hashes:
		for worker in storage.WORKERS.values():
			if not worker["works"] or not worker["filters"]:
				continue

			group_id = db.get_employee(worker["user_id"]).group_id

			for bookmaker in worker["filters"].bookmakers:
				if request.pair.second.bookmaker == bookmaker.name and request.pair.sportName in bookmaker.live.sports:
					await messages.send_miss_bet(group_id, request.pair)
					storage.MISSED_BETS_STORAGE.append(request.key_match)

	return status.HTTP_200_OK


# handler to get info about all users to frontend
@app.get("/employees")
async def employees():
	from . import db
	from config import bot

	all_employees = db.get_all_employees()

	employees = [
		{
			"name": employee.name,
			"group": (await bot.get_chat(employee.group_id)).title,
			"works": storage.WORKERS.get(employee.user_id, {}).get("works", False),
			"filters": storage.WORKERS.get(employee.user_id, {}).get("filters", {}),
		} for employee in all_employees
		if employee.group_id
	]

	return employees


class RequestLoginToken(BaseModel):
	token: str

@app.post("/token")
async def token(request: RequestLoginToken):
	if not request.token:
		return status.HTTP_400_BAD_REQUEST

	from . import db
	employee = db.get_employee_by_token(request.token)

	if employee:
		return employee.user_id
	else:
		return status.HTTP_401_UNAUTHORIZED


