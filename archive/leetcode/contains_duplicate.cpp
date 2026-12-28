#include <bits/stdc++.h>
using namespace std;

bool containsDuplicate(vector<int>& nums) {
    unordered_set<int> seen;
    for(int num : nums){
        if(!seen.insert(num).second){
            return true;
        }
    }
    return false;
}

int main(){
    ios_base::sync_with_stdio(false);
    cin.tie(nullptr);
    vector<int> nums = {1,2,3,1};
    cout << containsDuplicate(nums) << "\n";
    return 0;
}