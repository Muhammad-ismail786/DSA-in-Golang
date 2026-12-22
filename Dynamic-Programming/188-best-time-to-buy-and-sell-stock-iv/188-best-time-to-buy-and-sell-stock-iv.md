
# 188. Best Time to Buy and Sell Stock IV | Optimized Dynamic Programming

## Intuition

The goal is to maximize stock trading profit while completing at most `k` transactions.

A transaction consists of buying and then selling one stock. We cannot buy another stock before selling the current one.

We use Dynamic Programming with two states:

- `buy[t]`: Maximum profit after buying a stock for transaction `t`.
- `sell[t]`: Maximum profit after completing at most `t` transactions.

For every stock price, we have two choices:

1. Buy the stock if it improves our previous buying state.
2. Sell the stock if it increases our previous selling state.

If `k >= n / 2`, unlimited transactions are possible, so we can collect every positive price difference between consecutive days.

## Approach

1. Calculate the number of days using `len(prices)`.

2. Check whether `k >= n / 2`.
   - If true, perform unlimited transactions.
   - Add every positive difference between consecutive prices.
   - Return the accumulated profit.

3. Otherwise, initialize two DP arrays:
   - `buy` with a very small integer to represent impossible buying states.
   - `sell` with `0` because no transaction initially means zero profit.

4. Iterate through every stock price.

5. For each price, iterate through transactions from `1` to `k`.

6. Update the buying state:

   `buy[t] = max(buy[t], sell[t - 1] - price)`

7. Update the selling state:

   `sell[t] = max(sell[t], buy[t] + price)`

8. Return `sell[k]` as the maximum achievable profit.

## Complexity

- **Time complexity:** `O(n * k)` for the DP approach. The unlimited-transactions optimization takes `O(n)`.

- **Space complexity:** `O(k)` because we maintain two arrays of size `k + 1`.

## Code

```go
func maxProfit(k int, prices []int) int {

    n := len(prices)

    // Unlimited transactions optimization
    if k >= n/2 {
        profit := 0

        for i := 1; i < n; i++ {
            if prices[i] > prices[i-1] {
                profit += prices[i] - prices[i-1]
            }
        }

        return profit
    }

    buy := make([]int, k+1)
    sell := make([]int, k+1)

    for t := 1; t <= k; t++ {
        buy[t] = -1 << 60
    }

    for _, price := range prices {
        for t := 1; t <= k; t++ {

            buy[t] = max(
                buy[t],
                sell[t-1]-price,
            )

            sell[t] = max(
                sell[t],
                buy[t]+price,
            )
        }
    }

    return sell[k]
}
```
