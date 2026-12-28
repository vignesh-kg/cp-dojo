#include <bits/stdc++.h>
using namespace std;

// Type aliases
using ll = long long;
using ull = unsigned long long;
using ld = long double;
using pii = pair<int, int>;
using pll = pair<ll, ll>;
using vi = vector<int>;
using vll = vector<ll>;

void solve(){
    ll num;
    cin >> num;

    ll sum = (num * (num + 1))/2;

    int n;

    for(int i = 0; i < num-1; ++i){
        cin >> n;
        sum -= n;
    }

    cout << sum << "\n";
}

int main(){
    ios_base::sync_with_stdio(false);
    cin.tie(nullptr);

    solve();

    return 0;
}