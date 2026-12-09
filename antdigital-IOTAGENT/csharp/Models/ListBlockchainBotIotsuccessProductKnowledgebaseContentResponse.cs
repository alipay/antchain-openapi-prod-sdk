// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    public class ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse : TeaModel {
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

        // 过滤后总条数
        [NameInMap("total")]
        [Validation(Required=true)]
        public long? Total { get; set; }

        // 当前页码（从 1 起）
        [NameInMap("page_index")]
        [Validation(Required=true)]
        public long? PageIndex { get; set; }

        // 每页条数（最大 100）
        [NameInMap("page_size")]
        [Validation(Required=true)]
        public long? PageSize { get; set; }

        [NameInMap("items")]
        [Validation(Required=true)]
        public List<OpenApiKbDocumentInfo> Items { get; set; }

    }

}
