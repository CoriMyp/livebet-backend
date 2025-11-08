from dataclasses import dataclass

from . import PairOneOutcome, CalculatedBetWithUsers


@dataclass
class AcceptBet:
    pair: PairOneOutcome
    bet: CalculatedBetWithUsers
    sum: float
    coef: float
    time: str
    userId: int
