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

void solve(ll num){
    while(num != 1){
        cout << num << " ";
        if(num % 2 == 0){
            num /= 2;
        } else {
            num = (num * 3) + 1;
        }
    }
    cout << num << "\n";
}

int main(){
    ios_base::sync_with_stdio(false);
    cin.tie(nullptr);

    ll num;
    cin >> num;
    solve(num);

    return 0;
}