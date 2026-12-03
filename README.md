# Maximum non-overlapping code size at word length nine

[Original question / 原题](https://github.com/Crazykimwipe/non-overlapping-code-thresholds)

Let S(q) be the maximum number of length-nine words over a q-letter alphabet such that no nonempty proper prefix of any codeword is a suffix of any codeword, including itself. Put B(q)=max over 1≤a<q of a⁸(q−a). Then S(q)=B(q) except for the following ten alphabets. The table gives all exceptions and an optimal witness in the parameterization below.

| q | S(q) | a, x, u, v, endpoint mask |
|---:|---:|---|
| 2 | 14 | 1,0,1,0,5 |
| 3 | 656 | 2,2,0,0,0 |
| 4 | 9,805 | 3,2,0,0,0 |
| 5 | 76,816 | 4,2,0,0,0 |
| 6 | 411,481 | 5,1,0,0,0 |
| 7 | 1,697,233 | 6,1,0,0,0 |
| 13 | 440,835,566 | 11,4,0,0,0 |
| 14 | 869,648,562 | 12,3,0,0,0 |
| 15 | 1,635,481,828 | 13,2,0,0,0 |
| 23 | 76,882,157,763 | 20,3,0,0,0 |

**Previously known range.** Stanovnik, Moškon and Mraz tabulated maxima through q=6 and established the integer optimization used here. Yoshida gives the alphabet threshold for all lengths, in particular 24 for length nine, and asks which smaller alphabets are exceptional. That work gives full classifications at lengths seven and eight. This note supplies the length-nine classification below its already known threshold. [Stanovnik et al., Table 1](https://doi.org/10.1007/s10623-023-01344-z) · [Yoshida, threshold and previously classified lengths](https://github.com/Crazykimwipe/non-overlapping-code-thresholds) · [Chee, notation and partition-code theorem](https://arxiv.org/html/2611.28776v2#S2)

**Finite proof.** Set L₁=a, R₁=b=q−a, choosing a≥b by reversing the words. For i≥2 define Wᵢ=Σⱼ Lⱼ Rᵢ₋ⱼ with 1≤j<i. At each i<9 choose an integer 0≤Lᵢ≤Wᵢ and set Rᵢ=Wᵢ−Lᵢ. The cited partition theorem identifies S(q) exactly with the maximum W₉ over these choices.

Fix L₂=x, L₃=u, L₄=v. At higher levels it suffices to set each Lᵢ to 0 or Wᵢ. To see this, start at i=8 and work downwards. With all later endpoint orientations fixed, the objective is a polynomial in the remaining split variables. Give variables Lⱼ and Rⱼ weight j. Every substitution using the convolution preserves total weight nine, counting a,b as weight one. Consequently the polynomial is affine in Lᵢ whenever 2i>9, after Rᵢ=Wᵢ−Lᵢ is used. Its maximum on the integer interval occurs at an endpoint. Doing this for each later orientation before maximizing over orientations proves sufficiency. At level eight the slope is b−a≤0, so always take L₈=0. Bits 0,1,2 of the endpoint mask select Lᵢ=Wᵢ at levels 5,6,7 respectively.

For each fixed orientation, a,x,u, the objective in v has degree at most two by the same weight argument. Exact evaluations at v=0,1,2 recover its integer coefficients, using formal polynomial evaluation if W₄<2. The maximum on 0≤v≤W₄ is attained at an endpoint or one of the nearest integers to the vertex of a concave quadratic. The accompanying calculation checks these candidates for every q=2,…,23, every a from ceil(q/2) to q−1, every x from 0 to ab, and every u from 0 to a(ab−x)+bx. It prints B(q), S(q) and a feasible maximizing witness for each alphabet. The known threshold deals with every q≥24. AI-assisted computation for independent review.

The exceptional status of q=23 also follows from Yoshida's threshold, and the five witnesses for q=7,13,14,15,23 lie in the published two-letter-level family. The new calculation provides matching upper bounds and the complete classification at length nine.


## Reproduce

- `go run batch4-nine-codes-check.go`
