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

	extension<TLeft, T1, K1>(Joined<JoinRoot<TLeft>, T1, K1> row) where K1 : struct {
		public TLeft Left => row.Previous.Row;
		public T1? Right => row.Slot;
	}

	extension<TLeft, T1, T2, K1, K2>(Joined<Joined<JoinRoot<TLeft>, T1, K1>, T2, K2> row) where K1 : struct where K2 : struct {
		public TLeft Left => row.Previous.Previous.Row;
		public T1? Right => row.Previous.Slot;
		public T2? Right2 => row.Slot;
	}

	extension<TLeft, T1, T2, T3, T4, T5, K2, K3>(Joined<Joined<Joined<Joined<JoinResult<TLeft, T1>, T2, K2>, T3, K3>, T4>, T5> row) where K2 : struct where K3 : struct {
		public TLeft Left => row.Previous.Previous.Previous.Previous.Left;
		public T1? Right => row.Previous.Previous.Previous.Previous.Right;
		public T2? Right2 => row.Previous.Previous.Previous.Slot;
		public T3? Right3 => row.Previous.Previous.Slot;
		public T4? Right4 => row.Previous.Slot;
		public T5? Right5 => row.Slot;
	}
}
