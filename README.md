# Late Rimiter

**🚧 WIP 🚧**

My implementation of a rate limitter written in Go using Redis locally.

## Algorithms

### Token Bucket

We create a "bucket" for each type of request/set of requests we want to rate limit. Each bucket has a set number of tokens that is refilled periodically up to a certain limit of tokens.

Everytime a request is made with a bucket we perform the following operations:

1. Check if bucket contains more than 1 token(s)
2a. If it does, then we take a token out of the bucket and forward the request
2b. Otherwise, the request is dropped and we return a 429 response 

## Installation & Setup

### Prerequisites

- Golang
- Redis
