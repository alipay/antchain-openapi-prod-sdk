// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.BOT.Models
{
    public class QueryIotxDevicesRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 个人会话凭据，≤128 字符
        [NameInMap("consumer_token")]
        [Validation(Required=true)]
        public string ConsumerToken { get; set; }

        // 查询单次操作回执，≤128 字符；不能与 cursor/limit 同时传
        [NameInMap("operation_id")]
        [Validation(Required=false)]
        public string OperationId { get; set; }

        // 分页游标，≤256 字符
        [NameInMap("cursor")]
        [Validation(Required=false)]
        public string Cursor { get; set; }

        // 每页数量，默认 20，最大 100
        [NameInMap("limit")]
        [Validation(Required=false)]
        public long? Limit { get; set; }

    }

}
