from dataclasses import dataclass
from datetime import datetime as dt
from typing import Dict, Any


@dataclass
class LogBetAccept:
	key_match: str
	key_outcome: str
	data: Dict[str, Any]
	correct_data: Dict[str, Any]
	percent: float
	created_at: dt
	ev_profit: float | None
	real_profit: float | None
	user_id: int

@dataclass
class League:
	id: int
	league_name1: str
	league_name2: str
	bookmaker1: str
	bookmaker2: str

@dataclass
class Team:
	uuid: str
	team_id1: int
	team_id2: int
	team_name1: str
	team_name2: str