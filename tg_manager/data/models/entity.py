from datetime import datetime as dt
from pydantic import BaseModel
from typing import Any


# entities for CalculatedBetWithUsers
class CalculatedBet(BaseModel):
	originalAmount: float
	adjustedAmount: float
	percentage: float

class CalculatedBetWithUsers(BaseModel):
	calcBet: CalculatedBet
	usersCount: int


# entities for PairOneOutcome
class Odd(BaseModel):
	value: float
	raw: Any

class Outcome(BaseModel):
	outcome: str
	roi: float
	margin: float
	score1: Odd
	score2: Odd
	marketType: int

class Match(BaseModel):
	bookmaker: str
	leagueName: str
	homeScore: float
	awayScore: float
	homeName: str
	awayName: str
	matchId: str
	createdAt: dt

class PairOneOutcome(BaseModel):
	first: Match
	second: Match
	outcome: Outcome
	isLive: bool
	sportName: str
	createdAt: dt


# filters
class LiveFilter(BaseModel):
	filter: bool
	sports: list[str]

class BookmakerFilter(BaseModel):
	name: str
	live: LiveFilter
	prematch: LiveFilter

class Filters(BaseModel):
	bookmakers: list[BookmakerFilter]
