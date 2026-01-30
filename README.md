# go-interstitial

Interstitial antibot endpoints


## Run in docker

```
$ make docker
$ docker run --rm -p "8000:8000"  -v "$(pwd)/config.yaml:/config.yaml" -e "CONFIG_PATH=/config.yaml" interstitial
```