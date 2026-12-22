// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    public class InitAntcloudMarketingagentCreativeChunkResponse : TeaModel {
        // 请求唯一ID，用于链路跟踪和问题排查
        [NameInMap("req_msg_id")]
        [Validation(Required=false)]
        public string ReqMsgId { get; set; }

        // 结果码，一般OK表示调用成功
        [NameInMap("result_code")]
        [Validation(Required=false)]
        public string ResultCode { get; set; }

        // 异常信息的文本描述
        [NameInMap("result_msg")]
        [Validation(Required=false)]
        public string ResultMsg { get; set; }

        // 已上传分片序号列表（从0开始）
        [NameInMap("uploaded_indices")]
        [Validation(Required=false)]
        public List<long?> UploadedIndices { get; set; }

        // 分片上传会话ID
        [NameInMap("upload_id")]
        [Validation(Required=false)]
        public string UploadId { get; set; }

        // 每片字节数（默认8MiB）
        [NameInMap("chunk_size")]
        [Validation(Required=false)]
        public long? ChunkSize { get; set; }

        // 总分片数
        [NameInMap("total_chunks")]
        [Validation(Required=false)]
        public long? TotalChunks { get; set; }

        // 会话状态：ACTIVE/COMPLETED/EXPIRED
        [NameInMap("status")]
        [Validation(Required=false)]
        public string Status { get; set; }

    }

}
