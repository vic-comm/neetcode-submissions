class MinStack:
    def __init__(self):
        self.arr = []
        self.prev_min = []

    def push(self, val: int) -> None:
        if len(self.arr) == 0:
            self.min = val
        elif val < self.min:
            self.prev_min.append(self.min)
            self.min = val
        self.arr.append(val)

    def pop(self) -> None:
        p = self.arr.pop()
        if p == self.min:
            if self.min in self.arr:
                return
            if len(self.prev_min) >= 1:
                self.min = self.prev_min.pop()

    def top(self) -> int:
        return self.arr[-1]

    def getMin(self) -> int:
        return self.min
