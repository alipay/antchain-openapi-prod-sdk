// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    public class ImportBlockchainBotIotsuccessExpertResponse : TeaModel {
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

        // 专家插件ID
        [NameInMap("expert_id")]
        [Validation(Required=true)]
        public string ExpertId { get; set; }

        // 乐观修订号，从1开始
        [NameInMap("revision")]
        [Validation(Required=true)]
        public string Revision { get; set; }

        // 依赖状态：READY/DISABLED/DEPENDENCY_UNAVAILABLE
        [NameInMap("availability")]
        [Validation(Required=true)]
        public string Availability { get; set; }

        // 导入或复用的资产映射
        [NameInMap("assets")]
        [Validation(Required=true)]
        public List<OpenApiExpertImportAssetItem> Assets { get; set; }

    }

}
