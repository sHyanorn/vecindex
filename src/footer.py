import struct,sys,re,pyarrow.parquet as pq,io
t=open(sys.argv[1],'rb').read(); size=int(re.search(r'/(\d+)',open(sys.argv[2]).read()).group(1))
n=struct.unpack('<I',t[-8:-4])[0]; print('file',size,'footer',n)
md=pq.read_metadata(io.BytesIO(b'PAR1'+t[-(n+8):]))
print(md.num_rows,md.num_row_groups,[md.row_group(0).column(j).path_in_schema for j in range(md.num_columns)])
tot=0
for i in range(min(md.num_row_groups,6)):
  g=md.row_group(i); print(i,g.num_rows,[ (g.column(j).data_page_offset,g.column(j).total_compressed_size) for j in range(g.num_columns)])
