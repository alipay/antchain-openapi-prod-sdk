// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class QueryRentalPayResponse : TeaModel {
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

        // 商家扣款请求号(回显)
        [NameInMap("request_no")]
        [Validation(Required=false)]
        public string RequestNo { get; set; }

        // 交易状态:INIT 待扣款 / SUBMITTED 已提交 / FAILED 扣款失败/ SUCCESS 扣款成功
        [NameInMap("status")]
        [Validation(Required=false)]
        public string Status { get; set; }

        // 扣款金额(分)
        [NameInMap("amount")]
        [Validation(Required=false)]
        public long? Amount { get; set; }

        // 实付金额(分),成功时存在
        [NameInMap("real_pay_amount")]
        [Validation(Required=false)]
        public long? RealPayAmount { get; set; }

        // 实收金额(分),成功时存在
        [NameInMap("real_receipt_amount")]
        [Validation(Required=false)]
        public long? RealReceiptAmount { get; set; }

        // 代扣完成时间,成功时存在
        [NameInMap("pay_finish")]
        [Validation(Required=false)]
        public string PayFinish { get; set; }

        // 扣款失败原因(失败时)
        [NameInMap("fail_reason")]
        [Validation(Required=false)]
        public string FailReason { get; set; }

        // 我方流水号
        [NameInMap("pay_order_no")]
        [Validation(Required=false)]
        public string PayOrderNo { get; set; }

        // 支付宝交易流水号
        [NameInMap("pay_trade_no")]
        [Validation(Required=false)]
        public string PayTradeNo { get; set; }

    }

}
