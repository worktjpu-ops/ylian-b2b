```shell
docker save -o ylian_b2b_pc_seller.tar ylian_b2b_pc_seller:latest
docker save -o ylian_b2b_h5_buyer.tar ylian_b2b_h5_buyer:latest
docker save -o ylian_b2b_admin_pc.tar ylian_b2b_admin_pc:latest

rm -rf *.tar.gz
tar -zcvf ylian_b2b_admin_pc.tar.gz ylian_b2b_admin_pc.tar
tar -zcvf ylian_b2b_h5_buyer.tar.gz ylian_b2b_h5_buyer.tar
tar -zcvf ylian_b2b_pc_seller.tar.gz ylian_b2b_pc_seller.tar

```