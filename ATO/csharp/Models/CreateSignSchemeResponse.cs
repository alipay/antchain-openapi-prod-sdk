// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class CreateSignSchemeResponse : TeaModel {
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

        // 签约单号，供对账与排查；后续改方案、发起、查询均以 order_id 定位
        [NameInMap("sign_no")]
        [Validation(Required=false)]
        public string SignNo { get; set; }

        // 签约单状态；创建成功后为 INIT，重复建单回显当前实际状态
        [NameInMap("status")]
        [Validation(Required=false)]
        public string Status { get; set; }

        // 落库的押金方案,DEPOSIT_FREE（仅免押）/ PREAUTH_ONLY（仅预授权）/ FREE_WITH_PREAUTH（免押&预授权）
        [NameInMap("deposit_type")]
        [Validation(Required=false)]
        public string DepositType { get; set; }

        // 落库的信用减免金额（分），供确认页与合同展示
        [NameInMap("credit_reduce_amount")]
        [Validation(Required=false)]
        public long? CreditReduceAmount { get; set; }

        // 动作集：是否需要预授权冻结（INIT 阶段由改方案重算，发起后不可变）
        [NameInMap("need_preauth")]
        [Validation(Required=false)]
        public bool? NeedPreauth { get; set; }

        // 动作集：是否需要代扣签约（含信用减免的方案为 true）
        [NameInMap("need_withhold")]
        [Validation(Required=false)]
        public bool? NeedWithhold { get; set; }

        // 动作集：是否需要合同签署（由订单进件时的 contractEnabled 决定，不由本接口修改）
        [NameInMap("need_contract")]
        [Validation(Required=false)]
        public bool? NeedContract { get; set; }

        // 签约场景: RENTAL（短租）
        [NameInMap("scene")]
        [Validation(Required=false)]
        public string Scene { get; set; }

    }

}
