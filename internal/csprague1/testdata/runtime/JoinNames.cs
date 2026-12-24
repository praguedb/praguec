// The slots of a query with several joins, by the names the Legacy family's
// result has, so that Joins.template reads both. Slots.cs has the names that
// Prague.Codegen gives.

using Prague.Core;

namespace Fresh;

static class JoinNames {
	extension<TLeft, T1, T2>(Joined<JoinResult<TLeft, T1>, T2> row) {
		public TLeft Left => row.Previous.Left;
		public T1? Right => row.Previous.Right;
		public T2? Right2 => row.Slot;
	}

	extension<TLeft, T1, T2, T3, T4, T5>(Joined<Joined<Joined<Joined<JoinResult<TLeft, T1>, T2>, T3>, T4>, T5> row) {
		public TLeft Left => row.Previous.Previous.Previous.Previous.Left;
		public T1? Right => row.Previous.Previous.Previous.Previous.Right;
		public T2? Right2 => row.Previous.Previous.Previous.Slot;
		public T3? Right3 => row.Previous.Previous.Slot;
		public T4? Right4 => row.Previous.Slot;
		public T5? Right5 => row.Slot;
	}
}
