CREATE TABLE eth_blocks (
    id bigserial,
    block_num bigint,
    txs text[],
    PRIMARY KEY (block_num)
);

---- create above / drop below ----

DROP TABLE eth_blocks;
