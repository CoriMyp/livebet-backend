from aiogram.fsm.state import State, StatesGroup


class Employee(StatesGroup):
    waiting_name = State()


class DelPairs(StatesGroup):
    waiting_mode = State()
    waiting_bookmaker1 = State()
    waiting_bookmaker2 = State()
    waiting_search_part = State()
    waiting_choosen = State()
    waiting_confirm = State()


class Logs(StatesGroup):
    waiting_date = State()


class InputBetData(StatesGroup):
    waiting_delete_reason = State()
    waiting_bet_proofs = State()
    waiting_data = State()


class Statistic(StatesGroup):
    waiting_filters = State()
